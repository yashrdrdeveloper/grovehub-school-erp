#!/usr/bin/env python3
"""Verify the relocated Platform operator code, not the empty cmd package."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys


OWNERS = ("foundation", "infrastructure", "integration", "identity", "audit")
PRODUCTION_PACKAGES = (
    "./launcher/internal/src/operations/command/...",
    "./launcher/internal/src/strategies/migrate",
    "./launcher/internal/src/strategies/serve",
    "./services/audit/internal/app/strategies/command/...",
    "./services/identity/internal/app/strategies/command/...",
)
TEST_PACKAGES = (
    "./launcher/internal/resources/tests/unit-test",
    "./launcher/internal/resources/tests/unit-test/operations/command/...",
    "./launcher/internal/resources/tests/unit-test/strategies/migrate",
    "./launcher/internal/resources/tests/unit-test/strategies/serve",
    "./services/audit/internal/resources/tests/unit-test/strategies/command/...",
    "./services/identity/internal/resources/tests/unit-test/strategies/command/...",
    "./services/foundation/internal/resources/tests/unit-test/bootstrap",
    "./services/infrastructure/internal/resources/tests/unit-test/bootstrap",
    "./services/integration/internal/resources/tests/unit-test/bootstrap",
    "./services/identity/internal/resources/tests/unit-test/bootstrap",
    "./services/audit/internal/resources/tests/unit-test/bootstrap",
)


def provider_packages():
    return tuple(
        path
        for owner in OWNERS
        for path in (f"./services/{owner}", f"./services/{owner}/internal/app/bootstrap/impl")
    )


def materialize_overlay_sources(overlay, created):
    for logical, replacement in sorted(overlay["Replace"].items()):
        destination = Path(logical)
        destination.parent.mkdir(parents=True, exist_ok=True)
        with destination.open("xb") as output:
            created.append(destination)
            with Path(replacement).open("rb") as source:
                shutil.copyfileobj(source, output)


def run_operator_tests(project, raw_profile, providers):
    # Coverage instrumentation needs the generated logical source paths.
    subprocess.run(
        [
            "go", "test", "-count=1", "-vet=off", "-covermode=atomic",
            "-coverpkg=" + ",".join(PRODUCTION_PACKAGES + providers),
            "-coverprofile=" + str(raw_profile),
            *PRODUCTION_PACKAGES, *providers, *TEST_PACKAGES,
        ],
        cwd=project,
        check=True,
        env={**os.environ, "GOWORK": "off"},
    )


def facade_source_ranges(root, project):
    sources = {
        "grovehub/services/" + owner + "/main.go": project / "services" / owner / "main.go"
        for owner in OWNERS
    }
    range_args = [str(source) + "=Bootstrap" for source in sources.values()]
    result = subprocess.run(
        ["go", "run", str(root / "scripts/testing/source_range/platform.go"), *range_args],
        cwd=root,
        check=True,
        capture_output=True,
        text=True,
    )
    parsed = json.loads(result.stdout)
    return {logical: tuple(parsed[str(source)]) for logical, source in sources.items()}


def block_is_in_operator_scope(block, facade_ranges):
    filename, location = block.rsplit(":", 1)
    if filename in facade_ranges:
        start, end = facade_ranges[filename]
        return start <= int(location.split(".", 1)[0]) <= end
    return any(
        part in filename
        for part in (
            "/launcher/internal/src/operations/command/",
            "/launcher/internal/src/strategies/migrate/",
            "/launcher/internal/src/strategies/serve/",
            "/internal/app/strategies/command/",
        )
    ) or filename.endswith("/internal/app/bootstrap/impl/operator.go")


def read_operator_coverage(raw_profile, facade_ranges):
    blocks = {}
    for line in raw_profile.read_text().splitlines()[1:]:
        block, statements, hits = line.split()
        if block_is_in_operator_scope(block, facade_ranges):
            count, previous = blocks.get(block, (int(statements), 0))
            blocks[block] = (count, max(previous, int(hits)))
    return blocks


def write_operator_profile(profile, blocks):
    with profile.open("w") as output:
        output.write("mode: atomic\n")
        for block, (statements, hits) in sorted(blocks.items()):
            output.write(f"{block} {statements} {hits}\n")


def report_coverage(project, profile, blocks):
    total = sum(statements for statements, _ in blocks.values())
    covered = sum(statements for statements, hits in blocks.values() if hits)
    if not total:
        raise RuntimeError("no operator source statements instrumented")
    subprocess.run(["go", "tool", "cover", "-func=" + str(profile)], cwd=project, check=True)
    print(f"Operator coverage: {covered}/{total} statements ({100 * covered / total:.2f}%)")
    if covered == total:
        return 0
    for block, (statements, hits) in sorted(blocks.items()):
        if not hits:
            print(f"uncovered: {block} ({statements} statements)", file=sys.stderr)
    return 1


def main():
    root = Path(__file__).resolve().parents[3]
    project = root / "backend/projects/platform"
    generated = project / ".generated/unit-coverage"
    generated.mkdir(parents=True, exist_ok=True)
    raw_profile = generated / "operator-raw.out"
    profile = generated / "operator.out"
    overlay = json.loads((project / ".generated/overlay.json").read_text())
    providers = provider_packages()
    created = []

    try:
        materialize_overlay_sources(overlay, created)
        run_operator_tests(project, raw_profile, providers)
        facade_ranges = facade_source_ranges(root, project)
        blocks = read_operator_coverage(raw_profile, facade_ranges)
        write_operator_profile(profile, blocks)
        return report_coverage(project, profile, blocks)
    finally:
        for path in reversed(created):
            path.unlink(missing_ok=True)


if __name__ == "__main__":
    sys.exit(main())
