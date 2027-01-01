# Frontend coding standards

## Routes and components
- When navigation or route structure changes, review affected desktop and mobile entry points, active states, deep links, and existing links to changed destinations.
- Before creating a component or interaction, check existing project components and the shadcn registry. Use or extend an existing project component or a suitable shadcn primitive when it meets the requirement. Create a new component only when neither is suitable; extract a shared component when multiple callers need the same reusable behavior.

- Define routes in `src/routes` with TanStack Router. Keep route wiring and guards in route files and feature UI in `src/features`. Regenerate `src/routeTree.gen.ts` with `pnpm generate-routes` after changing the route tree.
- Keep shared components in `src/components` and shadcn primitives in `src/components/ui`. Check the shadcn registry for a suitable primitive before implementing one and prefer it when it fits. Use the existing Tailwind styles and component variants.
- Follow the strict TypeScript and Biome settings in [tsconfig.json](tsconfig.json) and [biome.json](biome.json). Use `#/` for imports across `src` areas and relative imports within a feature.

## API and state

- Use the shared client in `src/lib/api` for HTTP requests and derive request and response types from `src/lib/api/schema.d.ts`. Handle API failures through `ApiError` or `isApiError`. For wire changes, follow the [shared HTTP contract workflow](../CODING_STANDARDS.md#shared-http-contract).
- Use TanStack Query for server state. Reuse the application's `QueryClientProvider`, locate query hooks in `src/hooks/queries`, and share key factories in `src/lib/query-keys.ts`. Include every input that changes the result in its query key. Invalidate affected keys after successful mutations.
- Use React state for state local to a component and Zustand for shared client state. Give data-driven views distinct pending, empty, error, and success states when each is possible.

## Notifications

- Use the shared `toastManager` for transient success feedback, such as a saved cover. Keep actionable errors near the relevant control.

## Forms

- Use React Hook Form for forms that need validation or submission state. Show submission failures to the user and keep field errors associated with their input.
- Follow the [shadcn React Hook Form pattern](https://ui.shadcn.com/docs/forms/react-hook-form) for new or changed fields. Compose `Controller` with `Field`, `FieldLabel`, and `FieldError`, and group controls with `FieldGroup`.

## Verification
For navigation or route-level flow changes, also run the affected Playwright tests with `pnpm test:e2e` from `frontend/`.

Run `pnpm check .`, `pnpm typecheck`, and `pnpm test` from `frontend/`. See the [frontend testing pattern](../docs/patterns/frontend-testing.md) for Vitest, Testing Library, and API mocks.
