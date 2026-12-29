# Frontend testing pattern

## Test boundaries

| Change | Test boundary |
| --- | --- |
| Pure transformation or validation | Vitest against the public function or schema |
| Form, navigation, or visible page state | Vitest, jsdom, and Testing Library against the rendered component or route |
| Query keys, invalidation, or client behavior | Vitest against the query hook or shared API client |
| Domain rules, SQL, or actual HTTP responses | [Backend tests](testing.md) |

Keep each test focused on one behavior. Use test names that describe the user action or expected result. For component tests, use `userEvent` for interaction and query by accessible role, name, or label. Use `findBy*` or `waitFor` for asynchronous results. See the [Tracks page tests](../../frontend/src/features/tracks/TracksPage.test.tsx) for form and page scenarios.

## API mocks

- Render with the real hooks and a fresh `QueryClient` for each test. Disable query retries when testing failures.
- Stub `fetch` at the HTTP boundary and restore the stub after each test. Keep mutable mock data local to the test.
- Use [API test helpers](../../frontend/src/lib/api/test-helpers.ts) for standard response envelopes. Match paths, methods, status codes, and payloads to the [OpenAPI contract workflow](../../CODING_STANDARDS.md#shared-http-contract).
- For mutation flows, assert visible results and the request fields that matter to the scenario. Keep request expectations explicit so an unexpected endpoint fails the test clearly.

Run `pnpm test` from `frontend/`. For a focused run, use `pnpm exec vitest run src/features/tracks/TracksPage.test.tsx` with the relevant test path. `pnpm typecheck` checks TypeScript source and tests.
