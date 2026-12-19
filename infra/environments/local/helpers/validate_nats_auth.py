from pathlib import Path
import json
import socket
import sys
from typing import Dict


def read_environment(path: str) -> Dict[str, str]:
    values = {}
    for line in Path(path).read_text().splitlines():
        if line and not line.startswith("#") and "=" in line:
            key, value = line.split("=", 1)
            values[key] = value
    return values


def main() -> None:
    values = read_environment(sys.argv[1])
    port = int(sys.argv[2])
    with socket.create_connection(("127.0.0.1", port), timeout=3) as client:
        client.settimeout(3)
        if not client.recv(4096).startswith(b"INFO "):
            raise SystemExit("NATS did not send the expected protocol greeting")
        connect = json.dumps(
            {"verbose": True, "user": values["NATS_USERNAME"], "pass": values["NATS_PASSWORD"]},
            separators=(",", ":"),
        ).encode()
        client.sendall(b"CONNECT " + connect + b"\r\nPING\r\n")
        response = bytearray()
        while b"PONG\r\n" not in response and b"-ERR" not in response:
            response.extend(client.recv(4096))
        if b"-ERR" in response or b"PONG\r\n" not in response:
            raise SystemExit("NATS URL credentials were rejected")


if __name__ == "__main__":
    main()
