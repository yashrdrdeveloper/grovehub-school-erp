#!/usr/bin/env python3
import subprocess

from scripts.local.helpers.setup import prepare_environment


def main() -> int:
    try:
        prepare_environment()
    except (OSError, RuntimeError, ValueError, subprocess.SubprocessError) as error:
        print(f"Local env setup failed: {error}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
