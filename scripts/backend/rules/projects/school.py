#!/usr/bin/env python3
"""Enforce School project ownership and dependency boundaries."""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[4] / "backend/projects/school"
IMPORT_RE = re.compile(r'(?m)^\s*(?:(\w+)\s+)?"([^"]+)"\s*(?://.*)?$')
MODULE = "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school"


def imports(source: str):
    return [(alias, path) for alias, path in IMPORT_RE.findall(source)]


def violations(path: Path, source: str):
    rel = path.as_posix().replace("/.generated/", "/")
    issues = []
    for forbidden in ("services/platform/", "services/school-platform-services/"):
        if forbidden in rel:
            issues.append(f"forbidden School path: {rel}")
            break
    if rel.startswith("internal/app/"):
        issues.append(f"forbidden project-level domain implementation: {rel}")

    service = re.match(r"services/([^/]+)/", rel)
    if service:
        allowed = {"bootstrap", "client", "internal"}
        remainder = rel.split("/", 2)[2]
        if remainder.split("/", 1)[0] not in allowed:
            issues.append(f"service implementation is public: {rel}")
    for alias, imported in imports(source):
        _ = alias
        platform_client = re.match(r"grovehub/services/[a-z][a-z0-9_]*/client/", imported) is not None
        shared_library = imported.startswith(("grovehub/libs/core/", "grovehub/libs/platform/"))
        if imported.startswith("grovehub/") and not platform_client and not shared_library:
            issues.append(f"School imports a non-public Platform package: {rel}: {imported}")
        if imported.startswith(MODULE + "/internal/generated/") and not rel.startswith("services/integration/"):
            issues.append(f"generated Platform SDK imported outside Integration: {rel}: {imported}")
        if imported.startswith(MODULE + "/services/integration/internal/") and service and service.group(1) != "integration":
            issues.append(f"service imports Integration implementation: {rel}: {imported}")
        if imported.startswith(MODULE + "/services/") and service:
            match = re.match(re.escape(MODULE) + r"/services/([^/]+)/(.*)", imported)
            if match and match.group(1) != service.group(1) and (
                match.group(2).startswith("internal/") or match.group(2).startswith("bootstrap/")
            ):
                issues.append(f"foreign service implementation import: {rel}: {imported}")
        if rel.startswith("launcher/") and imported.startswith(MODULE + "/services/") and "/internal/" in imported:
            issues.append(f"Launcher imports service implementation: {rel}: {imported}")
        if imported.startswith(MODULE + "/launcher/") and service:
            issues.append(f"service imports Launcher: {rel}: {imported}")
        if rel.startswith("services/integration/") and imported.startswith(MODULE + "/services/"):
            target = re.match(re.escape(MODULE) + r"/services/([^/]+)/", imported)
            if target and target.group(1) != "integration":
                issues.append(f"Integration imports School service: {rel}: {imported}")
        if rel.startswith("cmd/") and imported.startswith(MODULE + "/services/"):
            issues.append(f"CMD imports School service directly: {rel}: {imported}")

    if rel.startswith("services/") and "/controller/" in rel and "/internal/resources/tests/" not in rel:
        for forbidden in ("database/sql", "/repository/"):
            if forbidden in source:
                issues.append(f"controller owns persistence dependency {forbidden}: {rel}")
        if "/impl/" not in rel and "/helpers/" not in rel and "/constants/" not in rel:
            implementation = ROOT / path.parent / "impl" / path.name
            if not implementation.is_file():
                issues.append(f"controller contract has no same-name impl: {rel}")
            if re.search(r"(?m)^\s*func\s+", source) or re.search(r"(?m)^\s*type\s+\w+\s+struct\s*\{", source):
                issues.append(f"controller contract contains implementation: {rel}")
    if rel.startswith("services/") and "/internal/app/" in rel and "/repository/" not in rel:
        if any(token in source for token in ("ExecContext(", "QueryContext(", "QueryRowContext(", "BeginTx(")):
            issues.append(f"direct persistence operation outside Repository: {rel}")
        if '"gorm.io/gorm"' in source:
            issues.append(f"GORM dependency outside Repository: {rel}")
    if rel.startswith("launcher/"):
        for forbidden in ("/internal/app/repository/", "/internal/app/controller/", "/internal/app/entity/"):
            if forbidden in source:
                issues.append(f"Launcher imports implementation package: {rel}: {forbidden}")
        if "/config/" not in rel and "os.Getenv(" in source:
            issues.append(f"Launcher reads environment outside Configuration: {rel}")
    if rel.startswith("cmd/") and "/internal/" not in rel:
        for forbidden in ("database/sql", "/internal/app/", "/launcher/internal/"):
            if forbidden in source:
                issues.append(f"CMD is not thin: {rel}: {forbidden}")
    return issues


def check_fixtures():
    good = imports('import (\n "context"\n alias "example.test/pkg"\n)')
    if good != [("", "context"), ("alias", "example.test/pkg")]:
        return ["import parser fixture failed"]
    cases = [
        (Path("services/identity/internal/app/x.go"), f'import "{MODULE}/services/integration/internal/app/client/x"', "Integration implementation"),
        (Path("services/identity/internal/app/x.go"), f'import (\n remote "{MODULE}/services/integration/internal/app/client/x"\n)', "Integration implementation"),
        (Path("services/integration/internal/app/x.go"), f'import "{MODULE}/services/registry/internal/app/x"', "Integration imports School service"),
        (Path("services/identity/internal/app/x.go"), f'import "{MODULE}/services/registry/internal/app/repository/school"', "foreign service implementation import"),
        (Path("launcher/x.go"), f'import "{MODULE}/services/registry/internal/app/repository/school"', "Launcher imports implementation"),
        (Path("cmd/school/main.go"), f'import "{MODULE}/services/registry/internal/app/bootstrap"', "CMD imports School service"),
        (Path("services/registry/internal/app/controller/x.go"), 'import "database/sql"', "controller owns persistence"),
        (Path("services/identity/internal/app/controller/account/account.go"), "package account\nfunc handler() {}", "controller contract contains implementation"),
        (Path("services/registry/internal/app/services/x.go"), 'db.ExecContext(ctx, query)', "direct persistence operation"),
        (Path("services/integration/internal/app/client/platform/audit/x.go"), 'import "grovehub/services/audit/internal/app/dto/activity"', "non-public Platform package"),
        (Path("services/integration/internal/app/client/platform/audit/x.go"), 'import "grovehub/services/audit/dto"', "non-public Platform package"),
    ]
    for path, source, expected in cases:
        if not any(expected in issue for issue in violations(path, source)):
            return [f"negative architecture fixture failed: {expected}"]
    if violations(Path("services/identity/internal/app/x.go"), 'import "groove/core"'):
        return ["positive architecture fixture failed"]
    if violations(Path("services/integration/internal/app/client/platform/audit/x.go"), 'import "grovehub/services/audit/client/activity/dto"'):
        return ["public Platform client contract fixture failed"]
    return []


def main():
    errors = check_fixtures()
    for path in ROOT.rglob("*.go"):
        if any(part in {"vendor", ".git"} for part in path.parts):
            continue
        errors.extend(violations(path.relative_to(ROOT), path.read_text(errors="replace")))
    if errors:
        print("School architecture violations:", *sorted(set(errors)), sep="\n- ", file=sys.stderr)
        return 1
    print("School architecture boundaries passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
