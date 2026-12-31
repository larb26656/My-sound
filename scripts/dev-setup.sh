#!/bin/sh
set -eu

for tool in go node pnpm ffprobe process-compose air; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "Missing prerequisite: $tool (see README.md)." >&2
    exit 1
  fi
done

node -e 'const [major, minor] = process.versions.node.split(".").map(Number); if (major < 20 || (major === 20 && minor < 19) || (major === 22 && minor < 12) || major === 21) { console.error("Node.js 20.19+ or 22.12+ is required."); process.exit(1); }'

(cd backend && go mod download)
(cd frontend && pnpm install --frozen-lockfile)

if [ -e backend/.env ] || [ -L backend/.env ]; then
  echo "Keeping existing backend/.env."
else
  # noclobber protects a file created by another setup process in the meantime.
  if (set -C; sed -e 's/^MY_SOUND_PASSWORD=.*/MY_SOUND_PASSWORD=/' \
      -e 's/^MY_SOUND_JWT_SECRET=.*/MY_SOUND_JWT_SECRET=/' backend/.env.example > backend/.env) 2>/dev/null; then
    echo "Created backend/.env with empty password and JWT secret."
  else
    echo "Could not create backend/.env; check whether it already exists or is writable." >&2
    exit 1
  fi
fi

make backend:migrate
printf '\nSet MY_SOUND_USERNAME, MY_SOUND_PASSWORD, and MY_SOUND_JWT_SECRET in backend/.env before running make dev.\n'
