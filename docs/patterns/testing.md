# Backend testing pattern

Use the [glossary](../../GLOSSARY.md) to name scenarios. Give each test one primary behavior and assert its observable outcome. Choose the boundary that owns the behavior, then place the test with that boundary.

## Test levels

| Change | Test boundary | Typical fixture |
| --- | --- | --- |
| Domain invariant or state transition | Domain unit test with real domain types | Real domain values; no database |
| Service branching, orchestration, or application error mapping | Service unit test | Real domain types and generated mocks for repository or module API ports |
| SQL constraints, filtering, ordering, pagination, or persistence after reopening | SQLite adapter test | `testkit.NewDatabase` or `testkit.Migrate` with production Goose Migrations |
| Gin routing, binding, response envelope, or API-visible behavior of one adapter | HTTP adapter test through `RegisterRoutes` | Isolated SQLite database, real service, and the production error middleware |
| MCP tool registration, argument handling, results, or client-visible errors | MCP adapter test through `RegisterTools` | Isolated SQLite database, real service, and in-memory MCP transports |
| Assembled wiring, authentication, File or media mounting, or a cross-module flow | App integration test | `apptest.NewApp` and in-process `ServeHTTP` |
| A selected happy flow that must travel over HTTP | Network E2E test | `apptest.NewApp` plus a local TCP listener in the test process |
| Configuration loading, application construction, route or tool wiring, lifecycle, or startup | Bootstrap test | Explicit config, or `apptest.PrepareApp` when data must exist before startup |
| Atomic writes across modules | Real orchestrator and SQLite | Isolated database, or the assembled app when the flow depends on wiring |

Add a case at another level when it proves a different outcome. For example, test sort tie-breakers in the SQLite adapter and verify pagination metadata through HTTP. Use existing coverage for simple pass-through calls. See the [HTTP API pattern](./http.md#verify-at-the-route-boundary) for route-level checks and the [module scaffold](./module-scaffold.md#tests) for where a new module's tests belong.

## Placement

Keep each test next to the code whose contract it proves. Nested features under a parent module follow the same layout.

```text
internal/modules/{module}/
  domain/{entity}_test.go              # Domain invariants and transitions
  service/{entity}_test.go             # Service branching and orchestration
  adapter/http/handler_test.go         # HTTP contract for this adapter
  adapter/mcp/handler_test.go          # MCP tool contract, when the module exposes tools
  adapter/sqlite/repository_test.go    # Persistence behavior
  app_test.go                          # Assembled-app scenarios for this feature
  e2e_test.go                          # Selected network happy flows
internal/bootstrap/
  *_test.go                            # Config, construction, wiring, lifecycle, startup
internal/testkit/
  database.go                          # Isolated SQLite fixtures for adapter tests
  http.go                              # HTTP request and envelope helpers
  apptest/                             # Application test factory
```

HTTP and MCP adapter tests use an external test package such as `http_test` or `mcp_test`. Bootstrap imports those adapters, so a same-package adapter test that imported bootstrap would cycle. SQLite adapter tests can use the adapter's own package.

App integration and network E2E tests live with the feature they describe. Those tests import the application factory, which constructs bootstrap.

Bootstrap tests describe bootstrap behavior: loading configuration, constructing the application, mounting routes and tools, process lifecycle, and startup work such as migrating preexisting files. Split a mixed file by scenario so each remaining case still belongs to the behavior it exercises.

## Fixtures

Choose the smallest fixture that can observe the outcome.

- Domain tests construct real aggregates and value objects. They do not open a database.
- Service tests use real domain types. Generate interface mocks with `gomock` when the test needs a port. Use a real SQLite repository when the scenario is about collaboration with persistence rather than a mocked branch.
- SQLite adapter tests open an isolated database with production connection settings and Migrations. Seed through domain factories and the owning adapter where practical. Reopen the database when the scenario depends on persisted state surviving a new connection.
- HTTP adapter tests mount only that module's `RegisterRoutes` on `httpx.NewRouter`, which already installs the production error middleware. Wire a real service and SQLite repository. Authentication middleware is installed when the application is assembled, so an isolated adapter test covers credentials only when that test mounts the middleware itself.
- MCP adapter tests register the module's tools on an MCP server and call them through a client session. Cover tool names, argument handling, successful results, and client-visible errors.
- App integration tests construct the production application with the factory and send requests through the assembled router with `httptest`. Use this fixture for authentication, File and media mounting, and flows that cross modules.
- Network E2E tests construct the same application, serve it on a local TCP listener, and send requests with an HTTP client. Keep the listener and application in the test process.
- Focused construction failures and startup cases may build only the dependencies they need. `apptest.OpenApp` constructs from an explicit config when the schema already exists.

Use `testkit.Request`, `testkit.DecodeSuccess[T]`, and `testkit.DecodeFailure` for in-process HTTP assertions. Check persisted state when the scenario depends on a write.

## Application test factory

`apptest.NewApp` constructs the production application through the explicit-config constructor. It does not read environment variables and does not call `LoadConfig`, so results stay independent of the process environment.

Default configuration is isolated and deterministic:

- A temporary SQLite database and a temporary file-storage root
- Production Goose Migrations applied to that database
- Test login credentials and API key
- HTTP listen address `:0`

Optional configure functions run before database initialization. They can override individual fields, including explicit zero values such as an empty API key. Migration uses the final database path after those overrides, then the factory constructs the application. Cleanup closes the application, cancels its context, and lets the temporary directories go away with the test.

```go
app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
    cfg.APIKey = ""
    cfg.AppURL = "https://media.example.com/app"
})
```

`NewApp` is the ordinary path. When a scenario must prepare data before startup, use `PrepareApp`, seed through the returned pool, then call `Start` or `TryStart`:

```go
prepared := apptest.PrepareApp(t)
// Insert rows or files that must exist before the application starts.
app := prepared.Start()
```

`PrepareApp` migrates the final database path and leaves the schema ready. `TryStart` returns construction errors for cases such as an empty database path or an invalid application URL. `OpenApp` constructs from a config whose schema must already exist; it does not apply Migrations.

## App integration and network E2E

An app integration test exercises the assembled application in process. It uses `apptest.NewApp`, sends requests through the router with `httptest`, and asserts wiring, authentication, and cross-module results.

A network E2E test sends HTTP over a real local listener. Construct the application with the factory, serve the router on that listener, and use an HTTP client. Keep both the listener and the application in the test process. This coverage shows that a selected happy flow works over the network stack from an in-process listener.

```go
app := apptest.NewApp(t)
server := httptest.NewServer(app.Router)
t.Cleanup(server.Close)

response, err := server.Client().Get(server.URL + "/healthz")
```

Use app integration tests for most assembled-app behavior. Add a network E2E case when the outcome depends on a real client, listener, or absolute URL that in-process `ServeHTTP` would not exercise.

## Test grouping

- Group tests by the function or method under test: use a top-level `Test<FunctionOrMethod>` and a `t.Run` subtest for each scenario.
- For HTTP controllers, group tests by API operation, such as `TestCreateItem`, with a subtest for each scenario.
- For MCP tools, group tests by tool name and cover successful results and client-visible errors.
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

An HTTP adapter fixture can stay this small:

```go
func newItemRouter(t *testing.T) *gin.Engine {
    t.Helper()
    pool := testkit.NewDatabase(t)
    repo := itemsqlite.NewRepository(pool)
    router := httpx.NewRouter()
    itemhttp.NewHandler(service.New(repo)).RegisterRoutes(router.Group("/api/v1/items"))
    return router
}
```

## File naming and commands

- Use `*_test.go` for the default suite. Existing HTTP, SQLite, app integration, and network E2E tests can run in that suite.
- Use `*_it_test.go` for tests that belong in the tagged integration suite. Include `//go:build integration` and `// +build integration`. Leave helpers untagged when the default suite also uses them.
- From the repository root, run `make backend:test-unit` for the default suite and `make backend:test-integration` for the tagged suite, which also includes default tests. From `backend/`, the equivalent commands are `go test ./...` and `go test -tags=integration ./...`. Use `go test -race ./...` for meaningful concurrency changes. `make backend:check-test-conventions` checks file names and tags.
