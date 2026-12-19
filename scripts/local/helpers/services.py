import os
import signal
import subprocess
import time
from pathlib import Path
from typing import Optional
from urllib.error import URLError
from urllib.request import urlopen

from scripts.local.constants import REPO_ROOT, ROOT_ENV, RUNTIME_DIR
from scripts.local.helpers.env_file import read_values


SERVICES = (
    ("school", "backend/projects/school", "school-backend", "127.0.0.1:8002"),
    ("internal-tool", "backend/projects/internal-tool", "internal-tool-backend", "127.0.0.1:8003"),
)


def start_platform(hot_reload: bool = False) -> None:
    healthy = _is_healthy("http://127.0.0.1:8001/health")
    restart = not healthy
    if healthy and hot_reload and not _backend_uses_air():
        print("Switching the managed Platform process to Air hot reload")
        restart = True
    if restart:
        if not healthy:
            print("Platform is recorded as running but is unhealthy; restarting managed Platform/Gateway processes")
        _run(["make", "backend-stop"])
    environment = dict(os.environ)
    if hot_reload:
        environment["BACKEND_HOT_RELOAD"] = "1"
    _run(["make", "backend-start"], env=environment)
    _wait_http("http://127.0.0.1:8001/health", "Platform", 60)
    _wait_http("http://127.0.0.1:8000/health", "Edge Gateway", 30)


def start_projects() -> None:
    env = {**os.environ, **read_values(ROOT_ENV)}
    for name, project, binary_name, address in SERVICES:
        project_id = env.get("SCHOOL_PLATFORM_PROJECT_ID" if name == "school" else "INTERNAL_TOOL_PLATFORM_PROJECT_ID", "")
        if not project_id:
            raise RuntimeError(f"{name} project ID is missing; Registry project creation did not complete")
        if _is_healthy(f"http://{address}/health"):
            print(f"{name} is already running and healthy")
            continue
        _run(["make", "-C", project, "build"])
        binary = REPO_ROOT / ".runtime/bin" / binary_name
        log_path = RUNTIME_DIR / "logs" / f"{name}.log"
        pid_path = RUNTIME_DIR / "pids" / f"{name}.pid"
        log_path.parent.mkdir(parents=True, exist_ok=True)
        with log_path.open("ab") as log:
            process = subprocess.Popen(
                [str(binary)], cwd=REPO_ROOT, env=env, stdin=subprocess.DEVNULL,
                stdout=log, stderr=subprocess.STDOUT, start_new_session=True,
            )
        pid_path.parent.mkdir(parents=True, exist_ok=True)
        pid_path.write_text(f"{process.pid}\n", encoding="utf-8")
        _wait_http(f"http://{address}/health", name, 45, process, log_path)


def reload_edge_gateway_scope() -> None:
    """Reload project IDs after Registry onboarding updates the local env file."""
    _run(["bash", "scripts/backend/runtime/edge-gateway/stop.sh"])
    _run(["bash", "scripts/backend/runtime/edge-gateway/start.sh"])
    _wait_http("http://127.0.0.1:8000/health", "Edge Gateway", 30)


def stop_projects() -> None:
    for name, _, binary_name, _ in SERVICES:
        pid_path = RUNTIME_DIR / "pids" / f"{name}.pid"
        if not pid_path.exists():
            continue
        try:
            pid = int(pid_path.read_text(encoding="utf-8").strip())
        except (OSError, ValueError):
            pid_path.unlink(missing_ok=True)
            continue
        binary = str(RUNTIME_DIR / "bin" / binary_name)
        if not _process_matches(pid, binary):
            print(f"{name} PID file is stale; leaving the unrelated process untouched")
            pid_path.unlink(missing_ok=True)
            continue
        print(f"Stopping {name} (PID {pid})")
        try:
            if os.name == "posix":
                os.killpg(pid, signal.SIGTERM)
            else:
                os.kill(pid, signal.SIGTERM)
        except ProcessLookupError:
            pid_path.unlink(missing_ok=True)
            continue
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline and _process_matches(pid, binary):
            time.sleep(0.2)
        if _process_matches(pid, binary):
            try:
                if os.name == "posix":
                    os.killpg(pid, signal.SIGKILL)
                else:
                    os.kill(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
        pid_path.unlink(missing_ok=True)


def verify_services() -> None:
    checks = (
        ("Platform", "http://127.0.0.1:8001/health"),
        ("Edge Gateway", "http://127.0.0.1:8000/health"),
        ("School", "http://127.0.0.1:8002/health"),
        ("Internal Tool", "http://127.0.0.1:8003/health"),
    )
    failed = []
    for label, url in checks:
        if _is_healthy(url):
            print(f"[ready] {label}: {url}")
        else:
            print(f"[down]  {label}: {url}")
            failed.append(label)
    if failed:
        raise RuntimeError("Local health checks failed: " + ", ".join(failed))


def verify_frontend() -> None:
    if _is_healthy("http://127.0.0.1:4173"):
        print("[ready] Frontend: http://127.0.0.1:4173")
    else:
        raise RuntimeError("Frontend did not become healthy at http://127.0.0.1:4173")


def show_project_status() -> None:
    for name, _, _, address in SERVICES:
        state = "ready" if _is_healthy(f"http://{address}/health") else "down"
        print(f"[{state}] {name}: http://{address}/health")


def _wait_http(url: str, label: str, timeout: int, process: Optional[subprocess.Popen] = None,
               log_path: Optional[Path] = None) -> None:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if process is not None and process.poll() is not None:
            tail = ""
            if log_path and log_path.exists():
                tail = "\n" + "\n".join(log_path.read_text(errors="replace").splitlines()[-30:])
            raise RuntimeError(f"{label} exited with code {process.returncode}.{tail}")
        if _is_healthy(url):
            print(f"{label} is healthy at {url}")
            return
        time.sleep(1)
    tail = ""
    if log_path and log_path.exists():
        tail = "\n" + "\n".join(log_path.read_text(errors="replace").splitlines()[-30:])
    raise RuntimeError(f"{label} did not become healthy within {timeout} seconds.{tail}")


def _is_healthy(url: str) -> bool:
    try:
        with urlopen(url, timeout=2) as response:
            return 200 <= response.status < 300
    except (OSError, URLError):
        return False


def _process_matches(pid: int, binary: str) -> bool:
    if os.name == "nt":
        try:
            os.kill(pid, 0)
            return True
        except OSError:
            return False
    result = subprocess.run(["ps", "-p", str(pid), "-o", "command="], capture_output=True, text=True, check=False)
    return result.returncode == 0 and binary in result.stdout


def _backend_uses_air() -> bool:
    pid_path = RUNTIME_DIR / "pids" / "backend.pid"
    try:
        pid = int(pid_path.read_text(encoding="utf-8").strip())
    except (OSError, ValueError):
        return False
    if os.name == "nt":
        return False
    result = subprocess.run(["ps", "-p", str(pid), "-o", "command="], capture_output=True, text=True, check=False)
    command = result.stdout.lower()
    return result.returncode == 0 and "air" in command and "backend/.air.toml" in command


def _run(command: list[str], env=None) -> None:
    subprocess.run(command, cwd=REPO_ROOT, env=env, check=True)
