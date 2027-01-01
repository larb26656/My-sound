# Frontend testing pattern

## Test boundaries
For each changed user-visible behavior, identify a test that verifies it at the appropriate boundary. Add or update a test when existing coverage does not prove the behavior. If a behavior is not covered, explain the gap and why a test was not added.

Choose the smallest boundary that proves the behavior. Keep each test focused on one behavior and name it for the user action or expected result.

Prioritize the main user journeys and representative failures rather than enumerating every edge case. Add focused regression cases when issues are found. Parameterize related inputs when they share setup and assertions, while keeping distinct interactions and failure flows easy to read.

| Change | Test boundary |
| --- | --- |
| Pure transformation or validation | Small Vitest test against the public function or schema |
| Form or visible component state | Small Vitest test with jsdom and Testing Library against the component |
| Query keys, invalidation, or client behavior | Vitest against the query hook or shared API client |
| Navigation or a route-level user flow | Playwright with MSW at the network boundary |
| Domain rules, SQL, or actual HTTP responses | [Backend tests](testing.md) |

Use `userEvent` for component interactions and query by accessible role, name, or label. Render only the providers the component needs; use a fresh `QueryClient` per test and disable retries when testing failures. Do not add full-app router helpers for feature tests. Exercise route wiring and navigation in browser flows instead.

For Playwright flows, use Page Objects for locators and reusable page interactions. Declare locators as fields and initialize them in the constructor where possible. When a locator depends on a value available only during a test, use a parameterized locator method or factory instead. Group meaningful actions and their assertions in descriptive `test.step` blocks; avoid a separate step for every trivial action. Keep scenario intent and assertions in specs, and keep MSW handlers and fixtures separate from Page Objects.

For example, collection editing can have small function tests for validation or transformation and component tests for form behavior, submission errors, and visible results. A route flow can cover opening a collection, editing it, and seeing the updated details after navigation. Assert the request fields that matter to the scenario as well as the visible outcome; use backend tests for persistence and actual HTTP behavior.

## HTTP and fixtures

Mock HTTP at the network boundary with MSW when a test needs network responses. Keep real hooks and the shared client in the path so tests exercise their integration. Match paths, methods, status codes, and payloads to the [OpenAPI contract workflow](../../CODING_STANDARDS.md#shared-http-contract), and make unexpected requests fail clearly.

Give every test isolated fixtures and mutable mock state. Reset handlers and state between tests so order and parallel execution do not affect results. Keep scenario-specific data and assertions close to the test; share only small, useful fixture builders or response helpers.

Wait for observable readiness and outcomes: use Testing Library's `findBy*` or `waitFor` in component tests and Playwright's locator assertions or relevant network response in browser flows. Do not use fixed sleeps to wait for loading, navigation, or mutations.

## Running tests

Run `pnpm test` from `frontend/`. For a focused run, use `pnpm exec vitest run` with the relevant test path. `pnpm typecheck` checks TypeScript source and tests. Existing fetch-stub tests remain supported while their boundary coverage is retained.

## Browser tests

Run `pnpm exec playwright install chromium` once, then `pnpm test:e2e` from `frontend/`. The Playwright web server enables the browser MSW worker before rendering the application; each browser test gets a fresh page and mock state. Vitest tests use MSW's Node server and reset handlers after each test. Unexpected API requests fail the mock boundary.
