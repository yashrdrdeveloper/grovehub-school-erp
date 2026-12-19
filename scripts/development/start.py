#!/usr/bin/env python3
"""Start and verify the complete local development stack."""

import os
import subprocess

from scripts.local.constants import REPO_ROOT, ROOT_ENV
from scripts.local.helpers.infrastructure import initialize_database, start_infrastructure
from scripts.local.helpers.registry import provision_projects
from scripts.local.helpers.services import start_platform, start_projects, verify_frontend, verify_services
from scripts.local.helpers.setup import prepare_environment


def main() -> int:
    try:
        print("[1/8] Preparing local environment")
        prepare_environment(show_summary=False, prompt_optional_credentials=not ROOT_ENV.exists())
        print("[2/8] Starting PostgreSQL, NATS, and observability")
        start_infrastructure()
        print("[3/8] Preparing database roles, schemas, and grants")
        initialize_database()
        print("[4/8] Starting Platform with Air and the Edge Gateway")
        os.environ.setdefault("IDENTITY_ALLOWED_ORIGIN", "http://127.0.0.1:4173")
        start_platform(hot_reload=True)
        print("[5/8] Registering and activating project and tenant IDs through Registry")
        provision_projects()
        print("[6/8] Starting School and Internal Tool")
        start_projects()
        frontend_present = (REPO_ROOT / "frontend/projects/school").is_dir()
        if frontend_present:
            subprocess.run(["make", "frontend-start"], cwd=REPO_ROOT, check=True)
        else:
            print("[skip] Frontend: no frontend project exists in this checkout")
        print("[7/8] Starting Swagger UI")
        subprocess.run(["make", "swagger-start"], cwd=REPO_ROOT, check=True)
        print("[8/8] Checking infrastructure and application health")
        subprocess.run(["sh", "infra/environments/local/check.sh"], cwd=REPO_ROOT, check=True)
        verify_services()
        if frontend_present:
            verify_frontend()
    except (OSError, RuntimeError, ValueError, subprocess.SubprocessError) as error:
        print(f"Development startup stopped: {error}")
        print("Started services remain running. Fix the reported issue and rerun `make dev-start`.")
        return 1
    print("All local development services are running.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
