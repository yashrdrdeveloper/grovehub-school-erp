import subprocess
import time
import re
from typing import Optional
from urllib.parse import urlparse

from scripts.local.constants import INFRA_ENV_FILES, LOCAL_ROOT, REPO_ROOT, ROOT_ENV, SETUP_ROOT
from scripts.local.helpers.credentials import database_url
from scripts.local.helpers.env_file import read_values


def start_infrastructure() -> None:
    _run(["sh", str(LOCAL_ROOT / "start.sh")], cwd=REPO_ROOT)
    local = read_values(INFRA_ENV_FILES[0][0])
    postgres = read_values(INFRA_ENV_FILES[1][0])
    compose_project = local.get("LOCAL_COMPOSE_PROJECT", "groovehub-infra-local")
    compose_file = REPO_ROOT / "infra/databases/postgresql/topology/single-node/compose.yaml"
    env_file = INFRA_ENV_FILES[1][0]
    database = postgres.get("APP_DB_NAME", "groovehub_local")
    admin = postgres.get("POSTGRES_ADMIN_USER", "groovehub_local_admin")
    command = [
        "docker", "compose", "--project-name", compose_project,
        "--env-file", str(env_file), "-f", str(compose_file),
        "exec", "-T", "postgres", "pg_isready", "-U", admin, "-d", database,
    ]
    _wait_for(command, "PostgreSQL", timeout=60)


def initialize_database() -> None:
    local = read_values(INFRA_ENV_FILES[0][0])
    postgres = read_values(INFRA_ENV_FILES[1][0])
    compose_project = local.get("LOCAL_COMPOSE_PROJECT", "groovehub-infra-local")
    compose_file = REPO_ROOT / "infra/databases/postgresql/topology/single-node/compose.yaml"
    env_file = INFRA_ENV_FILES[1][0]
    database = postgres.get("APP_DB_NAME", "groovehub_local")
    admin = postgres.get("POSTGRES_ADMIN_USER", "groovehub_local_admin")
    base = [
        "docker", "compose", "--project-name", compose_project,
        "--env-file", str(env_file), "-f", str(compose_file),
        "exec", "-T", "postgres", "psql", "-v", "ON_ERROR_STOP=1",
        "-U", admin, "-d", database,
    ]

    print("Creating local Platform database roles")
    _run(base, input=(SETUP_ROOT / "platform-runtime-roles.sql").read_text())

    print("Applying Platform database migrations")
    environment = _root_environment()
    environment["LOCAL_DB_MIGRATIONS_USE_ADMIN_URL"] = "1"
    environment["LOCAL_DB_MIGRATION_ADMIN_URL"] = database_url(
        admin,
        postgres.get("POSTGRES_ADMIN_PASSWORD", ""),
        local.get("POSTGRES_HOST_PORT", "54329"),
        database,
    )
    _run(["make", "db-schema-init"], cwd=REPO_ROOT, env=environment)

    print("Granting and checking service database permissions")
    for script in ("grant_runtime_roles.sql", "check_runtime_roles.sql"):
        sql = (REPO_ROOT / "scripts/backend/rules/database" / script).read_text()
        _run(base, input=sql)

    print("Checking each service runtime database login over TCP")
    root_values = read_values(ROOT_ENV)
    for service in ("registry", "infrastructure", "foundation", "integration", "identity", "audit"):
        url = urlparse(root_values.get(f"{service.upper()}_DATABASE_URL", ""))
        if not url.hostname or not url.username or not url.password or not url.path:
            raise RuntimeError(f"{service} database URL is incomplete")
        environment = {**_root_environment(), "PGPASSWORD": url.password}
        command = [
            "docker", "compose", "--project-name", compose_project,
            "--env-file", str(env_file), "-f", str(compose_file),
            "exec", "-e", "PGPASSWORD", "-T", "postgres", "psql",
            "-h", "127.0.0.1", "-U", url.username, "-d", url.path.lstrip("/"),
            "-tAc", "select 1",
        ]
        result = subprocess.run(command, env=environment, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True)
        if result.returncode != 0:
            raise RuntimeError(f"{service} runtime database login failed: {result.stderr.strip()}")


def set_registry_bootstrap_permissions(granted: bool) -> None:
    """Temporarily let the local DB owner seed the first Registry operator."""
    root = read_values(ROOT_ENV)
    url = urlparse(root.get("DATABASE_URL", ""))
    if not url.username or not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", url.username):
        raise RuntimeError("DATABASE_URL must use a simple local PostgreSQL role name for Registry bootstrap")
    role = '"' + url.username.replace('"', '""') + '"'
    if granted:
        sql = (
            f"GRANT USAGE, CREATE ON SCHEMA registry TO {role};\n"
            f"GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA registry TO {role};\n"
            f"GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA registry TO {role};\n"
        )
    else:
        sql = (
            f"REVOKE ALL PRIVILEGES ON ALL TABLES IN SCHEMA registry FROM {role};\n"
            f"REVOKE ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA registry FROM {role};\n"
            f"REVOKE ALL ON SCHEMA registry FROM {role};\n"
        )
    local = read_values(INFRA_ENV_FILES[0][0])
    postgres = read_values(INFRA_ENV_FILES[1][0])
    command = [
        "docker", "compose", "--project-name", local.get("LOCAL_COMPOSE_PROJECT", "groovehub-infra-local"),
        "--env-file", str(INFRA_ENV_FILES[1][0]),
        "-f", str(REPO_ROOT / "infra/databases/postgresql/topology/single-node/compose.yaml"),
        "exec", "-T", "postgres", "psql", "-v", "ON_ERROR_STOP=1",
        "-U", postgres.get("POSTGRES_ADMIN_USER", "groovehub_local_admin"),
        "-d", postgres.get("APP_DB_NAME", "groovehub_local"),
    ]
    _run(command, input=sql)


def _root_environment() -> dict[str, str]:
    import os

    return {**os.environ, **read_values(ROOT_ENV)}


def _wait_for(command: list[str], label: str, timeout: int) -> None:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        result = subprocess.run(command, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=False)
        if result.returncode == 0:
            return
        time.sleep(2)
    raise RuntimeError(f"{label} did not become ready within {timeout} seconds")


def _run(command: list[str], *, cwd=None, env=None, input: Optional[str] = None) -> None:
    subprocess.run(command, cwd=cwd, env=env, input=input, text=True, check=True)
