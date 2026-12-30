"""Create timestamped Goose migrations and check their order against a base ref."""

import argparse
import re
import subprocess
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

MIGRATIONS_DIR = Path(__file__).resolve().parent.parent / "migrations"
TIMESTAMP_FORMAT = "%Y%m%d%H%M%S"
TIMESTAMPED_NAME = re.compile(r"^(\d{14})_[a-z0-9_]+\.sql$")
VERSION_PREFIX = re.compile(r"^(\d+)_")
TEMPLATE = """-- +goose Up
SELECT 'up SQL query';

-- +goose Down
SELECT 'down SQL query';
"""


def version_of(filename):
    match = VERSION_PREFIX.match(filename)
    return int(match.group(1)) if match else None


def parse_timestamp(filename):
    match = TIMESTAMPED_NAME.match(filename)
    if not match:
        return None
    try:
        return datetime.strptime(match.group(1), TIMESTAMP_FORMAT)
    except ValueError:
        return None


def latest_version(filenames):
    versions = [v for v in map(version_of, filenames) if v is not None]
    return max(versions, default=0)


def current_migrations(directory):
    return sorted(p.name for p in directory.glob("*.sql"))


def base_migrations(directory, base):
    result = subprocess.run(
        ["git", "ls-tree", "--name-only", base, "--", "."],
        cwd=directory,
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        sys.exit(f"Cannot list migrations at {base}: {result.stderr.strip()}")
    return [name for name in result.stdout.splitlines() if name.endswith(".sql")]


def next_timestamp(now, latest):
    """Return a UTC timestamp strictly later than the latest existing version."""
    timestamp = now.replace(microsecond=0, tzinfo=None)
    if latest >= int(timestamp.strftime(TIMESTAMP_FORMAT)):
        previous = datetime.strptime(str(latest), TIMESTAMP_FORMAT)
        timestamp = previous + timedelta(seconds=1)
    return timestamp.strftime(TIMESTAMP_FORMAT)


def create(directory, name, now):
    slug = re.sub(r"[^a-z0-9]+", "_", name.lower()).strip("_")
    if not slug:
        sys.exit("A migration name is required, e.g. NAME=add_example_table")
    version = next_timestamp(now, latest_version(current_migrations(directory)))
    path = directory / f"{version}_{slug}.sql"
    with path.open("x") as migration:
        migration.write(TEMPLATE)
    return path


def find_problems(base_files, current_files):
    problems = []
    base_latest = latest_version(base_files)

    for name in sorted(set(base_files) - set(current_files)):
        problems.append(f"{name}: already on the base branch and must not be removed or renamed")

    seen = {}
    for name in current_files:
        version = version_of(name)
        if version in seen:
            problems.append(f"{name}: version {version} is also used by {seen[version]}")
        elif version is not None:
            seen[version] = name

    for name in sorted(set(current_files) - set(base_files)):
        if parse_timestamp(name) is None:
            problems.append(f"{name}: use the name YYYYMMDDHHMMSS_<snake_case>.sql in UTC")
        elif version_of(name) <= base_latest:
            problems.append(
                f"{name}: version must be later than {base_latest}, the latest on the base "
                "branch; rename it with a newer UTC timestamp"
            )
    return problems


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("create").add_argument("name")
    commands.add_parser("check").add_argument("base")
    args = parser.parse_args()

    if args.command == "create":
        print(f"Created {create(MIGRATIONS_DIR, args.name, datetime.now(timezone.utc))}")
        return

    problems = find_problems(
        base_migrations(MIGRATIONS_DIR, args.base), current_migrations(MIGRATIONS_DIR)
    )
    if problems:
        for problem in problems:
            print(f"FAIL: {problem}", file=sys.stderr)
        sys.exit("Migration checks failed.")
    print("Migration checks passed.")


if __name__ == "__main__":
    main()
