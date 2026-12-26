# Coding standards

| Scope | Where to start |
| --- | --- |
| Go, Gin, SQLite, or Goose | [Backend agent guide](backend/AGENTS.md) |
| React, TypeScript, routing, or UI | [Frontend agent guide](frontend/AGENTS.md) |
| Product and domain terminology | [Glossary](GLOSSARY.md) |

## Shared HTTP contract

The [committed OpenAPI document](backend/internal/platform/apidocs/swagger.json) defines the HTTP contract. The backend owns the handlers, DTOs, annotations, status codes, envelopes, and pagination. The frontend derives wire types from the [generated schema](frontend/src/lib/api/schema.d.ts) and uses the shared client for transport. See the [OpenAPI decision](docs/adr/0005-openapi-generated-frontend-wire-client.md).

When changing a route or its wire behavior, update the Go handler, DTOs, and OpenAPI annotations together. Review affected frontend callers and tests for changes to fields, nullability, error codes, status codes, or pagination. Run these commands from the repository root.

```sh
make backend:openapi
make generate-api-client
make backend:check-openapi
make check-api-client
```

Include the regenerated files whose contents changed in the same change as their source. Change the annotations and DTOs to correct the generated contract.
