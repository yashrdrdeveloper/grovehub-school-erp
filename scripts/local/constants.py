from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
LOCAL_ROOT = REPO_ROOT / "infra" / "environments" / "local"
SETUP_ROOT = REPO_ROOT / ".runtime" / "local-setup"
RUNTIME_DIR = REPO_ROOT / ".runtime"
ROOT_ENV = REPO_ROOT / ".env"
ROOT_ENV_TEMPLATE = REPO_ROOT / ".env.example"

INFRA_ENV_FILES = (
    (LOCAL_ROOT / ".env", LOCAL_ROOT / ".env.example"),
    (
        REPO_ROOT / "infra/databases/postgresql/topology/single-node/.env",
        REPO_ROOT / "infra/databases/postgresql/topology/single-node/.env.example",
    ),
    (REPO_ROOT / "infra/messaging/nats/.env", REPO_ROOT / "infra/messaging/nats/.env.example"),
    (REPO_ROOT / "infra/observability/.env", REPO_ROOT / "infra/observability/.env.example"),
)

PLATFORM_SERVICES = (
    "registry",
    "infrastructure",
    "foundation",
    "integration",
    "identity",
    "audit",
)
