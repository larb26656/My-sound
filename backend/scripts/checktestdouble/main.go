// Command checktestdouble detects handwritten test types passed to interface ports.
package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

const allow = "testdouble:allow - "

type candidate struct {
	name    string
	pos     token.Pos
	allowed bool
}

func checkReturns(body *ast.BlockStmt, sig *types.Signature, check func(ast.Expr, types.Type)) {
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok || len(ret.Results) != sig.Results().Len() {
			return true
		}
		for i, expr := range ret.Results {
			check(expr, sig.Results().At(i).Type())
		}
		return true
	})
}

func main() {
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo, Tests: true, BuildFlags: []string{"-tags=integration"}}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if packages.PrintErrors(pkgs) != 0 {
		os.Exit(1)
	}
	failed := false
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		candidates := map[*types.TypeName]candidate{}
		for _, file := range pkg.Syntax {
			filename := pkg.Fset.Position(file.Pos()).Filename
			if !strings.HasSuffix(filename, "_test.go") || ast.IsGenerated(file) {
				continue
			}
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					ts := spec.(*ast.TypeSpec)
					obj, ok := pkg.TypesInfo.Defs[ts.Name].(*types.TypeName)
					if !ok || ts.Assign.IsValid() {
						continue
					}
					comment := ts.Doc
					if comment == nil && len(gen.Specs) == 1 {
						comment = gen.Doc
					}
					permitted := false
					if comment != nil {
						for _, c := range comment.List {
							t := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
							if strings.HasPrefix(t, allow) && strings.TrimSpace(strings.TrimPrefix(t, allow)) != "" {
								permitted = true
							}
						}
					}
					candidates[obj] = candidate{ts.Name.Name, ts.Pos(), permitted}
				}
			}
		}
		check := func(expr ast.Expr, target types.Type) {
			if target == nil || expr == nil {
				return
			}
			iface, ok := target.Underlying().(*types.Interface)
			if !ok || iface.NumMethods() == 0 {
				return
			}
			actual := pkg.TypesInfo.TypeOf(expr)
			if actual == nil {
				return
			}
			if p, ok := actual.(*types.Pointer); ok {
				actual = p.Elem()
			}
			named, ok := actual.(*types.Named)
			if !ok {
				return
			}
			c, ok := candidates[named.Obj()]
			if !ok || c.allowed {
				return
			}
			pos := pkg.Fset.Position(c.pos)
			key := fmt.Sprintf("%s:%d:%s", pos.Filename, pos.Line, c.name)
			if seen[key] {
				return
			}
			seen[key] = true
			failed = true
			cwd, err := os.Getwd()
			path := pos.Filename
			if err == nil {
				if rel, relErr := filepath.Rel(cwd, pos.Filename); relErr == nil {
					path = rel
				}
			}
			fmt.Fprintf(os.Stderr, "%s:%d: handwritten test double %s used as %s; use gomock or add // testdouble:allow - <reason>\n", path, pos.Line, c.name, target)
		}
		for _, file := range pkg.Syntax {
			if !strings.HasSuffix(pkg.Fset.Position(file.Pos()).Filename, "_test.go") {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.FuncDecl:
					if x.Body != nil {
						if sig, ok := pkg.TypesInfo.TypeOf(x.Name).(*types.Signature); ok {
							checkReturns(x.Body, sig, check)
						}
					}
				case *ast.FuncLit:
					if sig, ok := pkg.TypesInfo.TypeOf(x).(*types.Signature); ok {
						checkReturns(x.Body, sig, check)
					}
				case *ast.CallExpr:
					funType := pkg.TypesInfo.TypeOf(x.Fun)
					if funType == nil {
						break
					}
					sig, ok := funType.Underlying().(*types.Signature)
					if !ok {
						break
					}
					params := sig.Params()
					for i, arg := range x.Args {
						j := i
						if sig.Variadic() && j >= params.Len()-1 {
							j = params.Len() - 1
						}
						if j < 0 || j >= params.Len() {
							break
						}
						target := params.At(j).Type()
						if sig.Variadic() && j == params.Len()-1 && !x.Ellipsis.IsValid() {
							target = target.(*types.Slice).Elem()
						}
						check(arg, target)
					}
				case *ast.ValueSpec:
					if x.Type != nil {
						target := pkg.TypesInfo.TypeOf(x.Type)
						for _, val := range x.Values {
							check(val, target)
						}
					}
				case *ast.AssignStmt:
					if len(x.Lhs) == len(x.Rhs) {
						for i, rhs := range x.Rhs {
							check(rhs, pkg.TypesInfo.TypeOf(x.Lhs[i]))
						}
					}
				case *ast.CompositeLit:
					typ := pkg.TypesInfo.TypeOf(x)
					if typ == nil {
						break
					}
					s, ok := typ.Underlying().(*types.Struct)
					if !ok {
						break
					}
					for i, elt := range x.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							if id, ok := kv.Key.(*ast.Ident); ok {
								for j := 0; j < s.NumFields(); j++ {
									if s.Field(j).Name() == id.Name {
										check(kv.Value, s.Field(j).Type())
										break
									}
								}
							}
						} else if i < s.NumFields() {
							check(elt, s.Field(i).Type())
						}
					}
				}
				return true
			})
		}
	}
	if failed {
		os.Exit(1)
	}
	fmt.Println("Manual test double check passed.")
}
