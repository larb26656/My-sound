package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestManualTestDoubleCheck(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "checktestdouble")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build checker: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		name, annotation, use string
		reject                bool
	}{
		{"rejects parameter", "", "consume(reader{})", true},
		{"rejects assignment", "", "var r io.Reader = reader{}; _ = r", true},
		{"rejects struct field", "", "_ = holder{r: reader{}}", true},
		{"rejects returned double", "", "_ = func() io.Reader { return reader{} }()", true},
		{"allows documented exception", "// testdouble:allow - Simulates an IO failure.\n", "consume(reader{})", false},
		{"rejects exception without reason", "// testdouble:allow - \n", "consume(reader{})", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/checkfixture\n\ngo 1.25\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			source := "package fixture\nimport \"io\"\n" + tc.annotation + "type reader struct{}\nfunc (reader) Read([]byte) (int,error) { return 0, io.EOF }\ntype holder struct { r io.Reader }\nfunc consume(io.Reader) {}\nfunc exercise() { " + tc.use + " }\n"
			if err := os.WriteFile(filepath.Join(dir, "fixture_test.go"), []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off")
			out, err := cmd.CombinedOutput()
			if tc.reject && (err == nil || !strings.Contains(string(out), "fixture_test.go:")) {
				t.Fatalf("expected diagnostic; got %v\n%s", err, out)
			}
			if !tc.reject && err != nil {
				t.Fatalf("expected success; got %v\n%s", err, out)
			}
		})
	}
}
