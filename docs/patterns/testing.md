# Backend testing pattern

Test observable behavior and consequential risks at the boundary that can prove them. Prefer focused tests over pass-through unit tests, and avoid repeating every case at every level. Use the [glossary](../../GLOSSARY.md) in scenario names.

Keep unit tests alongside the code. Keep integration tests alongside their adapter, including SQLite, HTTP and MCP adapters. Cover SQL constraints and queries at SQLite; cover routing, binding and client-visible responses at HTTP or MCP. Use mocks or fakes when useful, including for external services, and assert interactions only when they matter to behavior. Generated mocks are available, but handwritten fakes are welcome.

Put end-to-end tests under `backend/tests/e2e/http/` or `backend/tests/e2e/mcp/`. Exercise critical flows through the actual HTTP or MCP interface and assembled application. Use `apptest.NewApp` where appropriate.

Tests must be independent. Each database integration or E2E test uses its own temporary SQLite database with production migrations, such as `testkit.NewDatabase` or `apptest.NewApp`. Use deterministic inputs and synchronize concurrent work. Assert persisted state when it matters.

Run `make backend:test-unit` for the default Go suite and `make backend:test-integration` for the integration-tagged suite. Use the `integration` build tag for tests excluded from the default suite; files named `*_it_test.go` must have that tag. Run `make backend:check-test-conventions` for tag consistency, and `make backend:check-generated-mocks` when generated mocks change.
