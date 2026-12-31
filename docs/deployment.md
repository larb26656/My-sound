# Deployment

Run from the repository root with Docker Compose installed. Set `MY_SOUND_PASSWORD` and `MY_SOUND_JWT_SECRET` in the shell or a root `.env` file, then run:

```bash
docker compose up -d --build
curl -f http://localhost:8080/healthz
```

Open http://localhost:8080 and sign in using the configured credentials; the default username is `admin`. The image applies Goose migrations at startup. Compose mounts `backend/data` on the host at `/app/data` in the container, preserving SQLite and uploads. Back up this directory before migrations or upgrades; stop the application to obtain a consistent SQLite backup, including any WAL and SHM files.

The `Check and publish image` workflow runs checks on pushes to `main`, then publishes a `linux/amd64` image to `ghcr.io/<owner>/<repository>` with `latest` and commit SHA tags. The repository must allow GitHub Actions to write packages. Use a SHA tag for reproducible deployments. When running the image directly, persist `/app/data` and configure `MY_SOUND_USERNAME`, `MY_SOUND_PASSWORD`, and `MY_SOUND_JWT_SECRET`.

See [configuration](configuration.md) for environment variables and reverse proxy settings.
