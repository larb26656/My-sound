# Configuration


The backend reads environment variables; defaults are in [backend/.env.example](../backend/.env.example). For Docker, configure the service environment in [docker-compose.yml](../docker-compose.yml).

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
