# My Sound

A self-hosted music application for uploading, organizing, and listening to your music, built with Go, React, and SQLite.

## Features

- Upload and play music from your own library
- Organize tracks into playlists and collections
- Resume playback
- Sign in with JWT-based authentication

## Run with Docker

Set `MY_SOUND_PASSWORD` and `MY_SOUND_JWT_SECRET` in your shell or a root `.env` file, then run:

```bash
docker compose up -d --build
```

Open http://localhost:8080 and sign in with the configured credentials. The default username is `admin`. SQLite data and uploads are stored in `backend/data/` on the host.

See the [deployment guide](docs/deployment.md) for configuration and backups.

## Local development

Install Go 1.25.7+, Node.js 20.19+ or 22.12+, pnpm, Make, FFmpeg (`ffprobe`), [Air](https://github.com/air-verse/air#installation), and [Process Compose](https://f1bonacc1.github.io/process-compose/installation/). From the repository root:

```bash
make dev-setup
# Set MY_SOUND_USERNAME, MY_SOUND_PASSWORD, and MY_SOUND_JWT_SECRET in backend/.env.
make dev
```

Setup installs dependencies and applies migrations; back up an existing database first. Open http://localhost:3000. Process Compose displays backend and frontend logs; press F10 and confirm to stop both.

See the [development guide](docs/development.md) for setup details, individual commands, tests, and migrations.

## Configuration

See the [configuration guide](docs/configuration.md) for environment variables and examples.

## Project structure

```text
frontend/   React and TypeScript application
backend/    Go API, migrations, and local data
docs/       Architecture decisions and development guides
```

## Documentation

- [Development guide](docs/development.md)
- [Configuration guide](docs/configuration.md)
- [Deployment guide](docs/deployment.md)
- [Domain glossary](GLOSSARY.md)
- [Architecture decisions](docs/adr/)
- [Backend patterns](docs/patterns/)
