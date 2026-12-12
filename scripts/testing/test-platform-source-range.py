#!/usr/bin/env python3
"""Regression tests for AST-based Go function source ranges."""

import json
from pathlib import Path
import subprocess


def main():
    root = Path(__file__).resolve().parents[2]
    helper = root / "scripts/testing/platform-source-range.go"
    fixtures = root / "scripts/testing/testdata/platform-source-range"
    cases = {
        "single-line.go": [3, 3],
        "nested-blocks.go": [3, 10],
    }
    for filename, expected in cases.items():
        source = fixtures / filename
        result = subprocess.run(
            ["go", "run", str(helper), str(source) + "=Bootstrap"],
            cwd=root,
            check=True,
            capture_output=True,
            text=True,
        )
        actual = json.loads(result.stdout)[str(source)]
        if actual != expected:
            raise SystemExit(f"{filename}: expected Bootstrap range {expected}, got {actual}")

    missing = subprocess.run(
        ["go", "run", str(helper), str(fixtures / "single-line.go") + "=Missing"],
        cwd=root,
        capture_output=True,
        text=True,
    )
    if missing.returncode == 0 or "top-level function Missing not found" not in missing.stderr:
        raise SystemExit("missing function declaration did not fail with a clear diagnostic")

    print("Platform source range AST regression fixtures passed")


if __name__ == "__main__":
    main()
