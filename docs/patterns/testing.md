# Backend testing pattern

Use the [glossary](../../GLOSSARY.md) to name scenarios. Give each test one primary behavior and assert its observable outcome. Choose the boundary that owns the behavior.

## Test layers

| Change | Test boundary |
| --- | --- |
| Domain invariant or state transition | Domain unit test with real domain types |
| Service branching, orchestration, or application error mapping | Service unit test with real domain types and mocked repository or module API ports where useful |
| SQL constraints, filtering, ordering, pagination, or persistence after reopening | SQLite adapter test with production Goose migrations |
| Gin routing, binding, response envelope, or API-visible behavior | `httptest` through `RegisterRoutes`, with a real service and SQLite repository |
| Authentication middleware or dependency wiring | Assembled app or middleware test at the boundary that owns the behavior |
| Atomic writes across modules | Real orchestrator and SQLite to check commit and rollback |

Add a case at another layer when it proves a different outcome. For example, test sort tie-breakers in the adapter and verify pagination metadata through HTTP. Use existing coverage for simple pass-through calls.

## Test grouping
- Group tests by the function or method under test: use a top-level `Test<FunctionOrMethod>` and a `t.Run` subtest for each scenario.
- For HTTP controllers, group tests by API operation, such as `TestCreateTrack`, with a subtest for each scenario.
- Use nested subtests for input variations within a scenario when useful.

## Fixtures and assertions

- Use fresh fixtures in each test. Put setup, action, and assertions in `// Arrange`, `// Act`, and `// Assert` sections. Use table-driven subtests for variations of one rule.
- Prefer fixed timestamps and explicit synchronization for concurrent scenarios. Keep important actions and assertions visible in the test body.
- When a test needs a mock for a Go interface, generate it with `gomock`; do not hand-write interface mocks or embed an interface to stub only selected methods. Use real implementations when they suit the test boundary.
- `make backend:check-test-conventions` detects handwritten test types passed to interface parameters, assignments, struct fields, and return values. For a necessary test double, annotate its type with `// testdouble:allow - <reason>`. The check only detects direct uses in test files; reviewers must still check other cases.
- Run `make backend:check-generated-mocks` to verify mockgen output in a temporary copy without changing the working tree.
- Put a `//go:generate` directive next to the interface declaration, using the project's pinned `mockgen` version and a `mocks` package alongside the interface. For example:

  ```go
  //go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository
  ```

  Run `go generate` in the interface's package whenever its mock is introduced or the interface changes, and include the directive and generated mock in the change. Reuse an existing generated mock when available. Assert call counts or ordering when those interactions affect correctness.
- Use `testkit.NewDatabase(t)` for an isolated temporary SQLite database with production settings and migrations. Use `testkit.Migrate` for tests that own their database or need to reopen it. Seed data through domain factories and the owning adapter or service where practical.
- Use `testkit.Request`, `testkit.DecodeSuccess[T]`, and `testkit.DecodeFailure` for HTTP assertions. Mount production routes and use the production error middleware to verify status, response fields, and stable error codes. Check persisted state when the scenario depends on a write. The [Playlist handler tests](../../backend/internal/bootstrap/playlist_test.go) show module-level routing and database setup.

## File naming and commands

- Use `*_test.go` for the default suite. Existing HTTP and SQLite tests can run in that suite.
- Use `*_it_test.go` for tests that belong in the tagged integration suite. Include `//go:build integration` and `// +build integration`. Leave helpers untagged when the default suite also uses them.
- From `backend/`, run `go test ./...` for the default suite and `go test -tags=integration ./...` for the tagged suite, which also includes default tests. Use `go test -race ./...` for meaningful concurrency changes. `make check-test-conventions` checks file names and tags.
