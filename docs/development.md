# Development

Run commands from the repository root. Install Go 1.25.7+, Node.js 20.19+ or 22.12+, pnpm, Make, FFmpeg (`ffprobe`), [Air](https://github.com/air-verse/air#installation), and [Process Compose](https://f1bonacc1.github.io/process-compose/installation/).

```bash
make dev-setup
# Set MY_SOUND_USERNAME, MY_SOUND_PASSWORD and MY_SOUND_JWT_SECRET in backend/.env.
make dev
```

Setup downloads Go modules, installs locked frontend dependencies, and applies pending migrations. It creates `backend/.env` only if absent, with an empty password and JWT secret; it preserves an existing file. Migrations can modify an existing database: back it up first. Re-run setup after dependency or migration changes. `DATABASE_PATH` supplied in the shell takes precedence over the environment file.

Process Compose displays backend and frontend logs. Air rebuilds the API and Vite reloads the frontend. Open http://localhost:3000; press F10 and confirm to stop both. The frontend proxies `/api` and `/media` to the backend on port 8080.

To run either server separately, use `make frontend` or `make backend:dev`. The backend target loads `backend/.env`.

## Commands and hooks


To enable the Git hooks, install [Lefthook](https://lefthook.dev/install/) and run `make hooks` from the repository root. Run `make dev-setup` before committing frontend changes. When matching files are staged, the pre-commit hook checks backend formatting, lint, architecture, and OpenAPI consistency, and runs Biome and unit tests on the matching frontend files.

| Task                                         | Command                                              |
| -------------------------------------------- | ---------------------------------------------------- |
| Start frontend after installing dependencies | `make frontend`                                      |
| Prepare development dependencies and database | `make dev-setup`                                     |
| Run both development servers with live reload | `make dev`                                           |
| Run backend with `.env` loaded               | `make backend:dev`                                   |
| Build backend binary                         | `make backend:build`                                 |
| Run backend tests                            | `make backend:test`                                  |
| Create a timestamped migration               | `make backend:migrate-create NAME=add_example_table` |
| Check new migrations against `origin/main`   | `make backend:check-migrations`                      |
| Apply migrations                             | `make backend:migrate`                               |
| Roll back one migration                      | `make backend:migrate-down`                          |
| Regenerate OpenAPI from Go annotations       | `make backend:openapi`                               |
| Build frontend                               | `cd frontend && pnpm build`                          |
| Run frontend tests                           | `cd frontend && pnpm test`                           |
| Check frontend lint and formatting           | `cd frontend && pnpm check`                          |
