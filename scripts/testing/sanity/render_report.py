from html import escape
from pathlib import Path
import sys
from typing import Mapping


def render(template_path: str, output_path: str, values: Mapping[str, str]) -> None:
    template = Path(template_path).read_text(encoding="utf-8")
    for key, value in values.items():
        template = template.replace("{{" + key + "}}", escape(value))
    Path(output_path).write_text(template, encoding="utf-8")


def main() -> None:
    if len(sys.argv) != 10:
        raise SystemExit("usage: render_report.py TEMPLATE RAW OUTPUT RESULT CLASS PASSED FAILED SCOPE TIMESTAMP")
    template_path, raw_path, output_path, result, result_class, passed, failed, scope, timestamp = sys.argv[1:]
    values = {
        "RESULT": result,
        "RESULT_CLASS": result_class,
        "PASSED": passed,
        "FAILED": failed,
        "SCOPE": scope,
        "TIMESTAMP": timestamp,
        "REPORT_OUTPUT": Path(raw_path).read_bytes().decode("utf-8", errors="replace"),
    }
    render(template_path, output_path, values)


if __name__ == "__main__":
    main()
