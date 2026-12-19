#!/usr/bin/env python3
"""Report and validate health for the local development stack."""

import subprocess
from urllib.error import URLError
from urllib.request import urlopen

from scripts.local.constants import REPO_ROOT


def healthy(url: str) -> bool:
    try:
        with urlopen(url, timeout=2) as response:
            return 200 <= response.status < 300
    except (OSError, URLError):
        return False


def main() -> int:
    checks = [
        ("Platform", "http://127.0.0.1:8001/health"),
        ("Edge Gateway", "http://127.0.0.1:8000/health"),
        ("School", "http://127.0.0.1:8002/health"),
        ("Internal Tool", "http://127.0.0.1:8003/health"),
    ]
    if (REPO_ROOT / "frontend/projects/school").is_dir():
        checks.append(("Frontend", "http://127.0.0.1:4173"))

    failures = []
    for name, url in checks:
        if healthy(url):
            print(f"[ready] {name}: {url}")
        else:
            print(f"[down]  {name}: {url}")
            failures.append(name)

    swagger_url = "http://127.0.0.1:8081"
    if healthy(swagger_url):
        print(f"[ready] Swagger UI: {swagger_url}")
    else:
        print(f"[down]  Swagger UI: {swagger_url}")
        failures.append("Swagger UI")

    infra = subprocess.run(
        ["sh", "infra/environments/local/check.sh"],
        cwd=REPO_ROOT,
        check=False,
    )
    if infra.returncode != 0:
        failures.append("local infrastructure")
    if failures:
        print("Development services need attention: " + ", ".join(failures))
        return 1
    print("All configured local development services are healthy.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
