#!/usr/bin/env python3
"""Check mockgen output without changing the working tree."""

import difflib
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parent.parent
DIRECTIVE = re.compile(r"^//go:generate\s+go\s+run\s+go\.uber\.org/mock/mockgen@\S+\s+.*?-destination=(\S+)", re.MULTILINE)


def main():
    sources = []
    for path in ROOT.rglob("*.go"):
        if any(part in {".git", "vendor"} for part in path.parts):
            continue
        for destination in DIRECTIVE.findall(path.read_text()):
            sources.append((path.relative_to(ROOT), pathlib.Path(destination)))
    if not sources:
        print("No mockgen directives found", file=sys.stderr)
        return 1

    with tempfile.TemporaryDirectory(prefix="my-sound-mock-check-") as tmp:
        copy = pathlib.Path(tmp) / "backend"
        shutil.copytree(ROOT, copy, ignore=shutil.ignore_patterns(".git", "data", "bin", "node_modules"))
        for directory in sorted({source.parent for source, _ in sources}):
            subprocess.run(["go", "generate", "-run=go.uber.org/mock/mockgen", "."], cwd=copy / directory, check=True)
        failed = False
        for source, destination in sources:
            relative = source.parent / destination
            original = ROOT / relative
            generated = copy / relative
            if not generated.is_file():
                print(f"Missing generated mock: {relative}", file=sys.stderr)
                failed = True
                continue
            before = original.read_text().splitlines(keepends=True) if original.is_file() else []
            after = generated.read_text().splitlines(keepends=True)
            if before != after:
                failed = True
                sys.stderr.writelines(difflib.unified_diff(before, after, fromfile=str(relative), tofile=f"generated/{relative}"))
                print(f"Regenerate with: (cd {source.parent} && go generate -run=go.uber.org/mock/mockgen .)", file=sys.stderr)
        if failed:
            return 1
    print("Generated mocks are up to date.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
