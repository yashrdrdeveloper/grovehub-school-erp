import os
import re
import shlex
import shutil
import stat
import tempfile
from pathlib import Path

ASSIGNMENT = re.compile(r"^(\s*)([A-Za-z_][A-Za-z0-9_]*)(\s*=)(.*)$")


def read_values(path: Path) -> dict[str, str]:
    values: dict[str, str] = {}
    if not path.exists():
        return values
    for line in path.read_text(encoding="utf-8").splitlines():
        match = ASSIGNMENT.match(line)
        if match:
            raw = match.group(4).strip()
            try:
                pieces = shlex.split(raw, comments=False, posix=True)
                values[match.group(2)] = " ".join(pieces)
            except ValueError:
                values[match.group(2)] = raw
    return values


def ensure_from_template(path: Path, template: Path) -> None:
    if path.exists():
        return
    if not template.is_file():
        raise FileNotFoundError(f"Missing environment template: {template}")
    path.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(template, path)
    os.chmod(path, stat.S_IRUSR | stat.S_IWUSR)


def merge_missing(path: Path, template: Path) -> None:
    """Append settings absent from an existing file without replacing its values."""
    current = read_values(path)
    missing: list[str] = []
    for line in template.read_text(encoding="utf-8").splitlines():
        match = ASSIGNMENT.match(line)
        if match and match.group(2) not in current:
            missing.append(line)
            current[match.group(2)] = match.group(4)
    if missing:
        with path.open("a", encoding="utf-8") as target:
            target.write("\n# Added by make local-setup-env; review values before changing them.\n")
            target.write("\n".join(missing) + "\n")
        os.chmod(path, stat.S_IRUSR | stat.S_IWUSR)


def write_values(path: Path, updates: dict[str, str]) -> None:
    lines = path.read_text(encoding="utf-8").splitlines() if path.exists() else []
    updated: set[str] = set()
    result: list[str] = []
    for line in lines:
        match = ASSIGNMENT.match(line)
        if match and match.group(2) in updates:
            key = match.group(2)
            result.append(f"{match.group(1)}{key}{match.group(3)}{shlex.quote(updates[key])}")
            updated.add(key)
        else:
            result.append(line)
    remaining = {key: value for key, value in updates.items() if key not in updated}
    if remaining:
        if result and result[-1] != "":
            result.append("")
        result.extend(f"{key}={shlex.quote(value)}" for key, value in remaining.items())
    atomic_write(path, "\n".join(result) + "\n")


def atomic_write(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    descriptor, temporary = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    try:
        os.fchmod(descriptor, stat.S_IRUSR | stat.S_IWUSR)
        with os.fdopen(descriptor, "w", encoding="utf-8") as target:
            target.write(content)
        os.replace(temporary, path)
        os.chmod(path, stat.S_IRUSR | stat.S_IWUSR)
    finally:
        if os.path.exists(temporary):
            os.unlink(temporary)
