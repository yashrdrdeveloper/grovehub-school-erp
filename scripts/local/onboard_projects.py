#!/usr/bin/env python3
"""Register and activate local School and Internal Tool projects and tenants."""

from scripts.local.helpers.registry import provision_projects


def main() -> int:
    try:
        print("Registering and activating local projects and their tenants through Platform Registry")
        provision_projects()
    except (OSError, RuntimeError, ValueError) as error:
        print(f"Project onboarding stopped: {error}")
        return 1
    print("School and Internal Tool projects and tenants are ready.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
