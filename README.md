# My Sound

A self-hosted music application with a Go backend, React frontend, SQLite persistence, and JWT login.

## Features

- **Music library** — upload tracks, organize playlists, and resume playback.
- **Login** — JWT access tokens with rotating refresh tokens and Session revocation.
- **OpenAPI-first API client** — the HTTP contract is annotated in Go, generated into `swagger.json`, and typed into the frontend wire client.
- **Local persistence** — SQLite with Goose migrations.

## Quick start

Run commands from the repository root. Docker Compose is required to run the container. Frontend development requires Node.js 20.19+ or 22.12+ and pnpm; local backend development requires Go 1.25.7+, Make, and FFmpeg (`ffprobe` on `PATH`).

Start the application with Docker Compose (set `MY_SOUND_PASSWORD` and `MY_SOUND_JWT_SECRET` in your shell or a root `.env` file first):

```bash
docker compose up -d --build
curl -f http://localhost:8080/healthz
```

The image applies Goose migrations and serves the app at **http://localhost:8080/**. SQLite data and uploaded files persist under `backend/data/` on the host. Sign in with the configured username (default `admin`) and password.

For local development with both servers and live reload, install Go 1.25.7+, Node.js 20.19+ or 22.12+, pnpm, Make, FFmpeg (`ffprobe`), [Process Compose](https://f1bonacc1.github.io/process-compose/installation/), and [Air](https://github.com/air-verse/air#installation), and ensure they are on `PATH`. Then run from the repository root:

```bash
make dev-setup
# Set MY_SOUND_USERNAME, MY_SOUND_PASSWORD, and MY_SOUND_JWT_SECRET in backend/.env.
make dev
```

`make dev-setup` downloads Go modules, installs the locked frontend dependencies, and applies pending migrations. It creates `backend/.env` from the example only if it does not exist, leaving the password and JWT secret empty for you to set; it never overwrites an existing file. Migration uses `DATABASE_PATH` from that file unless explicitly supplied in the shell, and can modify an existing database: back it up first if it contains data. Re-run `make dev-setup` after dependency or migration changes. If you use an existing `plot.db`, follow the migration instructions below before setup.

Process Compose opens a terminal interface for the API and Vite. The API rebuilds on backend source changes and Vite reloads frontend changes. Press F10 and confirm to stop both processes. The API runs from `backend/` with the same environment loading and `DATABASE_PATH` precedence as `make backend:dev`; Vite runs from `frontend/` and uses its usual environment files. Open **http://localhost:3000/**.

For frontend development with hot reload, start Vite separately (the dev server proxies `/api` to `http://localhost:8080`):

```bash
cd frontend
pnpm install
pnpm dev
```

Open **http://localhost:3000/**.

### Run the backend without Docker

```bash
cp backend/.env.example backend/.env
# Update the username, password, and JWT secret in backend/.env.
make backend:migrate
make backend:dev
```

The Makefile loads `backend/.env` for migrations and `make backend:dev`. An explicitly supplied `DATABASE_PATH` takes precedence over the file for both commands. Migration requires a nonempty `DATABASE_PATH`; the example file sets it to `data/my-sound.db`.

### Existing `plot.db` databases

The new default does not automatically move or merge an existing `plot.db`. Stop all My Sound processes and back up the database and its `-wal` and `-shm` files together, as well as the file storage directory. With the database cleanly closed, move or copy `plot.db` to `backend/data/my-sound.db` before starting the new version; preserve the existing `backend/data/files` directory. Do not overwrite an existing `my-sound.db`: choose which database to keep and restore from backup if needed. Alternatively, set `DATABASE_PATH` to the old database path for both migrations and the server; in Docker, mount the directory containing it and pass the path through the service environment. SQLite databases cannot be safely merged by renaming files.

## Configuration

The backend reads environment variables; defaults are in [backend/.env.example](backend/.env.example). For Docker, configure the service environment in [docker-compose.yml](docker-compose.yml).

| Variable                     | Default                 | Purpose                                                                                   |
| ---------------------------- | ----------------------- | ----------------------------------------------------------------------------------------- |
| `DATABASE_PATH`              | `data/my-sound.db`      | SQLite path relative to the backend working directory; Docker sets `/app/data/my-sound.db`   |
| `HTTP_ADDR`                  | `:8080`                 | HTTP listen address                                                                       |
| `APP_URL`                    | _(empty)_               | Externally accessible application origin or base URL used to compose local media URLs     |
| `WEB_ROOT`                   | _(empty)_               | Frontend build directory; the release image sets `/app/web`                               |
| `MY_SOUND_USERNAME`          | _(required)_            | Login username                                                                            |
| `MY_SOUND_PASSWORD`          | _(required)_            | Login password                                                                            |
| `MY_SOUND_JWT_SECRET`        | _(required)_            | HS256 secret for access JWTs                                                              |
| `MY_SOUND_ACCESS_TTL`        | `15m`                   | Access token lifetime                                                                     |
| `MY_SOUND_REFRESH_TTL`       | `168h`                  | Refresh token / Session lifetime                                                          |
| `MY_SOUND_API_KEY`           | _(empty)_               | Optional shared Bearer for `/api/v1` (scripts); empty = JWT login only                    |
| `MY_SOUND_FILE_STORAGE_ROOT` | `data/files`            | Upload storage path relative to the backend working directory; Docker sets `/app/data/files` |
| `MY_SOUND_FILE_BYTE_LIMIT`   | `52428800`              | Maximum upload size in bytes (50 MiB)                                                     |
| `MY_SOUND_FILE_MAX_LIFETIME` | `24h`                   | Maximum lifetime for upload links                                                         |
| `VITE_API_PROXY_TARGET`      | `http://localhost:8080` | Backend target for the Vite development proxy                                             |
| `VITE_API_BASE_URL`          | `/api/v1`               | Frontend API base URL                                                                     |
| `VITE_MY_SOUND_API_KEY`      | _(empty)_               | Optional: same secret as `MY_SOUND_API_KEY` for non-login clients                         |

Vite environment variables are applied when building the frontend; they are not container runtime settings.

### Local file storage

The local adapter stores files under `MY_SOUND_FILE_STORAGE_ROOT` in Buckets named `public` and `private`. Track audio is private. Track, Playlist, and Collection covers are public. Ready objects use a readable hierarchy such as `public/tracks/<track-id>/cover/<file-id>.webp` and `private/tracks/<track-id>/audio/<file-id>.mp3`. Pending uploads stay in a staging area until confirmation publishes the verified extension.

At startup, My Sound migrates Files that still use the former `covers` and `track-audio` Buckets and hashed object names onto this layout. The migration is recoverable: an interrupted run keeps the hashed objects until a retry finishes, then leftover hashed objects are discarded.

### Local media URLs and `APP_URL`

Leave `APP_URL` unset for local development. The backend then issues origin-relative read URLs such as `/media/public/tracks/<track-id>/cover/<file-id>.webp` for public covers and `/media/private/tracks/<track-id>/audio/<file-id>.mp3?expires=...&signature=...` for private audio. The storage adapter owns those URLs. Upload URLs stay on `/media/<fileID>`. Previously issued File ID URLs, including unexpired signed URLs, continue to work. Same-origin serving and the Vite `/media` proxy both work with those URLs.

Set `APP_URL` to the URL clients use to reach the app when generated links must be absolute, for example behind a reverse proxy:

- Origin only: `APP_URL=https://music.example.com` issues `https://music.example.com/media/public/...` and `https://music.example.com/media/private/...?expires=...&signature=...`.
- Origin with a base path: `APP_URL=https://music.example.com/sound` prefixes those paths with `/sound`. The proxy must strip `/sound` before forwarding to the backend, which continues to serve `/media/`.

`APP_URL` must be an absolute `http` or `https` URL with a host. Query strings, fragments, user info, and `.` or `..` path segments are rejected. Cover `cover_url` values use the issued public path URLs. Clients should request the returned URLs as issued.

## Container release

The `Check and publish image` workflow runs the shared checks on pushes to `main`, then builds and publishes a `linux/amd64` image to `ghcr.io/<owner>/<repository>` with `latest` and commit SHA tags. The repository must allow GitHub Actions to write packages. Pull the image by SHA for reproducible deployments, and persist `/data` for the SQLite database and uploaded files. Configure the required `MY_SOUND_USERNAME`, `MY_SOUND_PASSWORD`, and `MY_SOUND_JWT_SECRET` environment variables when starting the container.

## Development

To enable the Git hooks, install [Lefthook](https://lefthook.dev/install/) and run `make hooks` from the repository root. Install frontend dependencies with `cd frontend && pnpm install` before committing frontend changes. When matching files are staged, the pre-commit hook checks backend formatting, lint, architecture, and OpenAPI consistency, and runs Biome and unit tests on the matching frontend files.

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

## Architecture

```text
My-sound/
├── frontend/          # React + TypeScript, Vite, TanStack Router/Query, Tailwind CSS
├── backend/           # Go modular monolith with hexagonal ports and adapters
│   ├── cmd/api/       # HTTP API
│   ├── internal/      # auth, library, playlist, and other modules plus platform code
│   ├── migrations/    # Goose SQL migrations
│   └── data/          # Persistent local SQLite database
└── docs/              # Architecture decisions, patterns, and agent guidance
```

The backend uses Gin, SQLite, and Goose. API resources include `/api/v1/auth`, `/api/v1/tracks`, `/api/v1/playlists`, and `/api/v1/collections`; see `backend/internal/platform/apidocs/swagger.json`.

To add a module, follow [docs/patterns/module-scaffold.md](docs/patterns/module-scaffold.md).

## Project documentation

- [Domain glossary](GLOSSARY.md) — application terminology.
- [Architecture decisions](docs/adr/) — module boundaries and SQLite deployment.
- [Backend patterns](docs/patterns/) — implementation conventions.

The Docker image includes FFmpeg for confirming audio uploads.
