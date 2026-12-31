#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

failures=0
while IFS= read -r file; do
  if [[ "$(basename "$file")" == *_it_test.go ]] && ! grep -qE '^//go:build integration$' "$file"; then
    echo "FAIL: missing //go:build integration -> $file"
    failures=1
  fi
done < <(git ls-files '**/*_test.go')

if [[ "$failures" -ne 0 ]]; then
  exit 1
fi
echo "Test convention checks passed."
