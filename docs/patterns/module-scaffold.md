# Module scaffold

Use this layout when adding a module under `backend/internal/modules/`. Add packages and files as their responsibilities appear.

## Directory layout

```text
internal/modules/{module}/
  api/                   # Provider-owned contracts for other modules
  domain/
    {entity}.go          # Aggregate state, invariants, and transitions
    {entity}_test.go     # Domain tests with no database dependency
    error.go             # Module-specific application error definitions
  repository/
    {entity}.go          # Repository port and query types
  service/
    {entity}.go          # Application operations and service inputs
    {entity}_test.go     # Service tests with real domain types
  adapter/
    http/
      handler.go         # Gin routes and request handling
      handler_test.go    # HTTP adapter tests through RegisterRoutes
      request.go         # Request DTOs, query options, and binding tags
      response.go        # Response DTOs and domain-to-response mapping
    mcp/                 # Optional tool adapter
      handler.go
      handler_test.go    # MCP adapter tests through RegisterTools
    sqlite/
      {entity}.go        # SQL implementation of the repository port
      repository_test.go # Persistence tests with production Migrations
  app_test.go            # Assembled-app scenarios for this feature
  e2e_test.go            # Selected network happy flows, when needed
```

A parent module that nests features uses the same packages under each feature, for example `internal/modules/{module}/{feature}/adapter/http/`.

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `domain` | Own aggregate invariants and transitions. Define custom errors in `error.go` after checking the shared definitions. See [Application error pattern](./errors.md). |
| `repository` | Declare the persistence operations and query types that the module uses. See [Persistence pattern](./persistence.md). |
| `service` | Orchestrate domain operations through repository ports. Declare typed operation inputs here. See [Application service pattern](./application.md). |
| `adapter/http` | Register routes in `handler.go`, bind transport inputs defined in `request.go`, and serialize DTOs defined in `response.go`. See [HTTP API pattern](./http.md). |
| `adapter/sqlite` | Implement the repository port, map rows to domain values, and translate recognized storage errors. |

Use domain terms for entity types and filenames. Name the port `repository.Repository` for a module with a single repository. Use unexported HTTP DTOs such as `createItemRequest` and `itemResponse`.

## Bootstrap wiring

Construct module dependencies in `internal/bootstrap/wiring.go` and mount their HTTP handlers in `internal/bootstrap/app.go`.

1. Build the SQLite repository with the application's `database.Executor` (the `Pool`).
2. Pass the repository port to the module service.
3. For module-to-module calls, wire the implementation of the provider-owned API interface into the calling module. Construct cross-module use cases with the ports and transaction helper they need. See the [application service pattern](./application.md#module-to-module-calls).
4. Construct the handler with the service and call `RegisterRoutes` on the router group for that API.

Keep cross-module behavior in an orchestration service rather than bootstrap. See [cross-module use cases](./application.md#cross-module-use-case) for when to introduce one, dependency direction, and transaction ownership.

## Tests

Add tests with the packages they prove. Choose the level and fixture from the [backend testing pattern](./testing.md).

| Location | What the tests cover |
| --- | --- |
| `domain/{entity}_test.go` | Aggregate invariants, factories, and rejected transitions, with no database. |
| `service/{entity}_test.go` | Service branching, orchestration, and application error mapping. |
| `adapter/http/handler_test.go` | Routing, binding, response envelopes, and the client-facing HTTP contract. See [HTTP API pattern](./http.md#verify-at-the-route-boundary). |
| `adapter/mcp/handler_test.go` | Tool registration, arguments, results, and client-visible MCP errors, when the module exposes tools. |
| `adapter/sqlite/repository_test.go` | SQL constraints, filtering, ordering, pagination, error translation, and persistence after reopening. |
| `app_test.go` | Assembled wiring, authentication, File or media mounting, and cross-module flows for this feature, using the application test factory. |
| `e2e_test.go` | A selected happy flow over a real local HTTP listener in the test process. |

HTTP adapter tests use `package http_test` and MCP adapter tests use `package mcp_test`, so they can import the adapter without cycling through bootstrap. Keep bootstrap tests for configuration loading, application construction, route and tool wiring, lifecycle, and startup. Nested features keep the same files under `{module}/{feature}/`.

## Migrations

Add Goose SQL migrations under `migrations/` when the module introduces or changes persisted data. Include the applicable `-- +goose Up` and `-- +goose Down` sections. Use primary keys and unique constraints to enforce identity and uniqueness, and use `CHECK` constraints for invariants such as nonnegative stock. Apply and inspect migrations with `make migrate` and `make migrate-status`.

### Versioning

Name every new migration `YYYYMMDDHHMMSS_<snake_case>.sql` using UTC, so parallel branches rarely pick the same version. Create one with `make backend:migrate-create NAME=add_example_table`. Keep the existing sequential files (`000001`–`000013`) unchanged, and never rename or remove a migration that is already on `main`.

Goose rejects a pending migration whose version is older than the latest one applied to a database. Every new migration must therefore be later than the latest migration on `main`. Before merging, fetch `main` and run `make backend:check-migrations`; CI runs the same check. If a migration is out of order, rename it with a newer UTC timestamp and preserve the relative order of the migrations on your branch. Roll back or recreate any local database that already applied the old version. Do not enable Goose's `-allow-missing` option, so every database applies migrations in the same order.
