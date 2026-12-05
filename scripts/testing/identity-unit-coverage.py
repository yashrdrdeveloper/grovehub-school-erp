#!/usr/bin/env python3
"""Measure Identity coverage with generated source temporarily materialized."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys


def main():
    project = Path(__file__).resolve().parents[2] / "backend/projects/platform"
    output = Path(os.environ["RUNNER_TEMP"])
    profile = output / "identity-unit.cover"
    overlay = json.loads((project / ".generated/overlay.json").read_text())
    production = [
        "./services/identity",
        "./services/identity/client/...",
        "./services/identity/internal/app/...",
    ]
    created = []
    try:
        for logical, replacement in sorted(overlay["Replace"].items()):
            destination = Path(logical)
            destination.parent.mkdir(parents=True, exist_ok=True)
            with destination.open("xb") as target:
                created.append(destination)
                with Path(replacement).open("rb") as source:
                    shutil.copyfileobj(source, target)
        with (output / "identity-unit-test.log").open("w") as log:
            process = subprocess.Popen(
                ["go", "test", "-count=1", "-covermode=atomic",
                 "-coverpkg=" + ",".join(production),
                 "-coverprofile=" + str(profile), *production,
                 "./services/identity/internal/resources/tests/unit-test/..."],
                cwd=project, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                text=True,
            )
            for line in process.stdout:
                print(line, end="", flush=True)
                log.write(line)
            result = process.wait()
        if profile.exists() and profile.stat().st_size:
            with (output / "identity-unit-coverage.txt").open("w") as log:
                report = subprocess.run(
                    ["go", "tool", "cover", "-func=" + str(profile)],
                    cwd=project, text=True, stdout=subprocess.PIPE,
                    stderr=subprocess.STDOUT,
                )
                print(report.stdout, end="")
                log.write(report.stdout)
                if result == 0:
                    result = report.returncode
        return result
    finally:
        for path in reversed(created):
            path.unlink(missing_ok=True)


if __name__ == "__main__":
    sys.exit(main())
