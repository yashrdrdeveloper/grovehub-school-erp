#!/usr/bin/env python3
"""Start a managed process in a detached session and record its PID."""

import subprocess
import sys
from pathlib import Path


def main() -> int:
    if len(sys.argv) < 4:
        raise SystemExit("usage: launch.py LOG_FILE PID_FILE COMMAND [ARG ...]")

    log_path = Path(sys.argv[1])
    pid_path = Path(sys.argv[2])
    command = sys.argv[3:]
    log_path.parent.mkdir(parents=True, exist_ok=True)
    pid_path.parent.mkdir(parents=True, exist_ok=True)

    with log_path.open("ab") as log:
        process = subprocess.Popen(
            command,
            stdin=subprocess.DEVNULL,
            stdout=log,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )
    pid_path.write_text(f"{process.pid}\n", encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
