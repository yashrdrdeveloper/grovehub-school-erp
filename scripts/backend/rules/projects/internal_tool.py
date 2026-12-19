#!/usr/bin/env python3
"""Enforce the Internal Tool Integration project's Platform Identity boundary."""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[4] / "backend/projects/internal-tool"
IMPORT_RE = re.compile(r'(?m)^\s*(?:(\w+)\s+)?"([^"]+)"\s*(?://.*)?$')
MODULE = "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool"


def violations(path: Path, source: str):
    rel = path.as_posix().replace("/.generated/", "/")
    issues = []
    if rel.startswith("services/") and not rel.startswith("services/integration/"):
        issues.append(f"Internal Tool may contain only Integration here: {rel}")
    for _, imported in IMPORT_RE.findall(source):
        identity_client = imported.startswith("grovehub/services/identity/client/")
        shared_library = imported.startswith(("grovehub/libs/core/", "grovehub/libs/platform/"))
        if imported.startswith("grovehub/") and not identity_client and not shared_library:
            issues.append(f"non-Identity Platform dependency: {rel}: {imported}")
        allowed_internal = {MODULE + "/launcher"}
        if imported.startswith(MODULE + "/") and imported not in allowed_internal and not imported.startswith((MODULE + "/services/integration/", MODULE + "/launcher/")):
            issues.append(f"Internal Tool import is outside Integration: {rel}: {imported}")
    return issues


def main():
    errors = []
    fixtures = [
        ("services/integration/internal/app/client/platform/identity/client.go", 'import "grovehub/services/identity/client/account/dto"', False),
        ("services/integration/internal/app/client/platform/registry/client.go", 'import "grovehub/services/registry/client/tenant/dto"', True),
        ("services/integration/internal/app/client/platform/identity/client.go", 'import "grovehub/libs/core/http"', False),
    ]
    for relative, source, forbidden in fixtures:
        found = violations(Path(relative), source)
        if bool(found) != forbidden:
            errors.append(f"architecture fixture failed for {relative}: {found}")
    for path in ROOT.rglob("*.go"):
        if any(part in {"vendor", ".git"} for part in path.parts):
            continue
        errors.extend(violations(path.relative_to(ROOT), path.read_text(errors="replace")))
    if errors:
        print("Internal Tool architecture violations:", *sorted(set(errors)), sep="\n- ", file=sys.stderr)
        return 1
    print("Internal Tool Identity integration boundary passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
