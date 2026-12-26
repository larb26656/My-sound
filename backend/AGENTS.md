# Backend coding standards

## Implementation

- Keep domain rules in `domain`, use-case orchestration in `service`, persistence contracts in `repository`, and Gin and SQL in their adapters. Use the provider module's `api` package for cross-module calls. Compose dependencies in `internal/bootstrap`. See [architecture](../docs/patterns/architecture.md) for dependency rules.
- Pass `context.Context` from the caller through the service and repository. Let the service that owns an atomic operation open `WithinTransaction`. Use `database.Executor` for SQL so repository calls share that transaction.
- Return typed application errors for failures callers need to distinguish. Preserve wrapped causes and stable client-facing codes. Map transport input and output in HTTP DTOs, and use the shared `httpx` helpers.
- For a changed route, DTO, or error contract, follow the [shared HTTP contract workflow](../CODING_STANDARDS.md#shared-http-contract).

## Task-specific guidance

| Change | Read |
| --- | --- |
| Aggregate factories, invariants, or state transitions | [Domain](../docs/patterns/domain.md) |
| Service inputs, cross-module workflows, or transaction boundaries | [Application services](../docs/patterns/application.md) |
| Repository operations, constraints, or SQL error translation | [Persistence](../docs/patterns/persistence.md) |
| Route binding, response DTOs, or list pagination | [HTTP](../docs/patterns/http.md) |
| Error definitions, wrapping, or translation | [Errors](../docs/patterns/errors.md) |
| Shared helpers | [Platform](../docs/patterns/platform.md) |
| New module, migration, or bootstrap wiring | [Module scaffold](../docs/patterns/module-scaffold.md) |
| File ownership or storage access | [Application-owned file access](../docs/adr/0012-application-owned-file-access.md) |
| Tests, fixtures, or selecting the test boundary | [Backend testing](../docs/patterns/testing.md) |

## Verification

Run commands from the repository root. For Go changes, use `make backend:fmt-check`, `make backend:lint`, `make backend:check-arch`, and `make backend:test-unit`. For test changes, also run `make backend:check-test-conventions`. Use `make backend:test-integration` when changing integration paths. `make backend:test` runs the OpenAPI check and both Go test suites. See the [CI workflow](../.github/workflows/checks.yml) for the full set of checks.
