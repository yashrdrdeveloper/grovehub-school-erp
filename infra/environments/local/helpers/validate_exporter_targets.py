import json
import sys


def main() -> None:
    payload = json.load(sys.stdin)
    results = payload.get("data", {}).get("result", [])
    jobs = {row["metric"].get("job"): row["value"][1] for row in results}
    if jobs.get("postgresql") != "1" or jobs.get("nats") != "1":
        raise SystemExit(1)


if __name__ == "__main__":
    main()
