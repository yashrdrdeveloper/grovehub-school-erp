#!/usr/bin/env python3
"""Prepare and start the local infrastructure and backend projects."""

import subprocess

from scripts.local.constants import REPO_ROOT
from scripts.local.helpers.infrastructure import initialize_database, start_infrastructure
from scripts.local.helpers.registry import provision_projects
from scripts.local.helpers.services import start_platform, start_projects, verify_services
from scripts.local.helpers.setup import prepare_environment


def main() -> int:
    try:
        print("[1/6] Preparing local environment and optional provider credentials")
        prepare_environment(show_summary=False)
        print("[2/6] Starting local infrastructure and preparing the Platform database")
        start_infrastructure()
        initialize_database()
        print("[3/6] Starting Platform and Edge Gateway")
        start_platform()
        print("[4/6] Registering and activating School and Internal Tool projects and tenants")
        provision_projects()
        print("[5/6] Setting up Identity account access for the local tenants")
        subprocess.run(["make", "identity-bootstrap"], cwd=REPO_ROOT, check=True)
        print("[6/6] Starting School and Internal Tool and checking service health")
        start_projects()
        verify_services()
    except (OSError, RuntimeError, ValueError, subprocess.SubprocessError) as error:
        print(f"Local setup stopped: {error}")
        print("Completed services remain running. Fix the reported prerequisite and rerun `make local-setup`.")
        return 1
    print("Local infrastructure, Platform, School, and Internal Tool are ready.")
    print("Note: project and tenant IDs are registered and active. Service-specific workload grants for restricted API calls remain a separate Registry provisioning step.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
