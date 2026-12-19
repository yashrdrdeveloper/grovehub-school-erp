import os
import re
import shutil
import stat
from datetime import datetime
from urllib.parse import quote

from scripts.local.constants import INFRA_ENV_FILES, LOCAL_ROOT, PLATFORM_SERVICES, ROOT_ENV, ROOT_ENV_TEMPLATE
from scripts.local.helpers.credentials import (
    base64_key_or_generate,
    database_url,
    generated_value,
    runtime_role_passwords,
    workload_keypair,
)
from scripts.local.helpers.env_file import ensure_from_template, merge_missing, read_values, write_values
from scripts.local.helpers.prompts import oauth_credentials
from scripts.local.helpers.roles import write_runtime_role_sql


def prepare_environment(show_summary: bool = True, prompt_optional_credentials: bool = True) -> None:
    print("Preparing local-only env files. Secret values are written locally and never printed.\n")
    backup_existing_root_env()
    for path, template in INFRA_ENV_FILES:
        ensure_from_template(path, template)
    ensure_from_template(ROOT_ENV, ROOT_ENV_TEMPLATE)
    merge_missing(ROOT_ENV, ROOT_ENV_TEMPLATE)

    local_env = read_values(LOCAL_ROOT / ".env")
    postgres_path = INFRA_ENV_FILES[1][0]
    postgres = read_values(postgres_path)
    nats_path = INFRA_ENV_FILES[2][0]
    nats = read_values(nats_path)
    observability_path = INFRA_ENV_FILES[3][0]
    observability = read_values(observability_path)

    postgres_updates = {
        name: generated_value(postgres.get(name, ""))
        for name in ("POSTGRES_ADMIN_PASSWORD", "APP_DB_PASSWORD", "PG_EXPORTER_PASSWORD")
    }
    write_values(postgres_path, postgres_updates)
    postgres.update(postgres_updates)

    nats_updates = {"NATS_PASSWORD": generated_value(nats.get("NATS_PASSWORD", ""))}
    write_values(nats_path, nats_updates)
    nats.update(nats_updates)

    observability_updates = {
        "GRAFANA_ADMIN_PASSWORD": generated_value(observability.get("GRAFANA_ADMIN_PASSWORD", ""))
    }
    write_values(observability_path, observability_updates)
    observability.update(observability_updates)

    root = read_values(ROOT_ENV)
    template_values = read_values(ROOT_ENV_TEMPLATE)
    role_passwords = runtime_role_passwords()
    host_port = local_env.get("POSTGRES_HOST_PORT", "54329")
    database = postgres.get("APP_DB_NAME", "groovehub_local")
    app_user = postgres.get("APP_DB_USER", "groovehub_local_app")
    app_password = postgres.get("APP_DB_PASSWORD", "")
    updates = {
        "DATABASE_URL": database_url(app_user, app_password, host_port, database),
        "PLATFORM_REGISTRY_AUDIENCE": root.get("PLATFORM_REGISTRY_AUDIENCE") or "platform",
        "GROVEHUB_MESSAGING_PROVIDER": root.get("GROVEHUB_MESSAGING_PROVIDER") or "nats",
        "GROVEHUB_NATS_URL": (
            f"nats://{quote(nats.get('NATS_USERNAME', 'groovehub_local'), safe='')}:{quote(nats['NATS_PASSWORD'], safe='')}"
            f"@127.0.0.1:{local_env.get('NATS_CLIENT_HOST_PORT', '14222')}"
        ),
        "GROVEHUB_NATS_QUEUE_GROUP_PREFIX": root.get("GROVEHUB_NATS_QUEUE_GROUP_PREFIX") or "grovehub",
        "GROVEHUB_NATS_DURABLE_PREFIX": root.get("GROVEHUB_NATS_DURABLE_PREFIX") or "grovehub",
        "IDENTITY_RBAC_MODE": root.get("IDENTITY_RBAC_MODE") or "strict",
        "IDENTITY_INVITATION_KEY_B64": base64_key_or_generate(root.get("IDENTITY_INVITATION_KEY_B64", "")),
        "IDENTITY_SETUP_URL": root.get("IDENTITY_SETUP_URL") or "https://localhost/setup",
        "IDENTITY_RESET_URL": root.get("IDENTITY_RESET_URL") or "https://localhost/reset-password",
        "GROVEHUB_INTEGRATION_ENCRYPTION_KEY": base64_key_or_generate(
            root.get("GROVEHUB_INTEGRATION_ENCRYPTION_KEY", "")
        ),
        "GROVEHUB_GMAIL_REDIRECT_URI": root.get("GROVEHUB_GMAIL_REDIRECT_URI")
        or "http://localhost:8001/integrations/public/connections/oauth/gmail/callback",
        "GROVEHUB_OUTLOOK_REDIRECT_URI": root.get("GROVEHUB_OUTLOOK_REDIRECT_URI")
        or "http://localhost:8001/integrations/public/connections/oauth/outlook/callback",
        "SCHOOL_HTTP_ADDR": root.get("SCHOOL_HTTP_ADDR") or "127.0.0.1:8002",
        "SCHOOL_PLATFORM_URL": root.get("SCHOOL_PLATFORM_URL") or "http://127.0.0.1:8001",
        "INTERNAL_TOOL_HTTP_ADDR": root.get("INTERNAL_TOOL_HTTP_ADDR") or "127.0.0.1:8003",
        "INTERNAL_TOOL_PLATFORM_URL": root.get("INTERNAL_TOOL_PLATFORM_URL") or "http://127.0.0.1:8001",
    }
    for service in PLATFORM_SERVICES:
        key = f"{service.upper()}_DATABASE_URL"
        updates[key] = database_url(f"grovehub_{service}_runtime", role_passwords[service], host_port, database)
    updates.update(_workload_environment())
    for key in ("SCHOOL_WORKLOAD_SCOPES", "INTERNAL_TOOL_WORKLOAD_SCOPES"):
        updates[key] = root.get(key) or template_values.get(key, "")
    for key in ("SCHOOL_PLATFORM_PROJECT_ID", "INTERNAL_TOOL_PLATFORM_PROJECT_ID"):
        current_id = root.get(key, "")
        updates[key] = _registered_project_id(current_id)
        if current_id and not updates[key]:
            print(f"Ignoring invalid {key}; Registry will create and return a UUID during make local-setup.")

    if prompt_optional_credentials:
        gmail_id, gmail_secret = oauth_credentials(
            "Gmail",
            (
                "In Google Cloud Console, create/select a project and enable Gmail API.",
                "Open Google Auth Platform, configure consent and add your account as a test user.",
                "Create a Web application OAuth client and add the redirect URI shown below.",
                "Copy the client ID and client secret; keep the secret in this local prompt only.",
                "Official steps: https://developers.google.com/identity/protocols/oauth2/web-server",
                "Redirect URI: http://localhost:8001/integrations/public/connections/oauth/gmail/callback",
            ),
            root.get("GROVEHUB_GMAIL_CLIENT_ID", ""),
            root.get("GROVEHUB_GMAIL_CLIENT_SECRET", ""),
        )
        outlook_id, outlook_secret = oauth_credentials(
            "Outlook",
            (
                "Open Microsoft Entra admin center → App registrations → New registration.",
                "Add a Web redirect URI and grant delegated User.Read, Mail.Read and Mail.Send permissions.",
                "Open Certificates & secrets, create a client secret, and copy its value immediately.",
                "Official steps: https://learn.microsoft.com/en-us/graph/auth-register-app-v2",
                "Redirect URI: http://localhost:8001/integrations/public/connections/oauth/outlook/callback",
            ),
            root.get("GROVEHUB_OUTLOOK_CLIENT_ID", ""),
            root.get("GROVEHUB_OUTLOOK_CLIENT_SECRET", ""),
        )
    else:
        gmail_id = root.get("GROVEHUB_GMAIL_CLIENT_ID", "")
        gmail_secret = root.get("GROVEHUB_GMAIL_CLIENT_SECRET", "")
        outlook_id = root.get("GROVEHUB_OUTLOOK_CLIENT_ID", "")
        outlook_secret = root.get("GROVEHUB_OUTLOOK_CLIENT_SECRET", "")
    updates["GROVEHUB_GMAIL_CLIENT_ID"] = gmail_id
    updates["GROVEHUB_GMAIL_CLIENT_SECRET"] = gmail_secret
    updates["GROVEHUB_OUTLOOK_CLIENT_ID"] = outlook_id
    updates["GROVEHUB_OUTLOOK_CLIENT_SECRET"] = outlook_secret

    write_values(ROOT_ENV, updates)
    write_runtime_role_sql(role_passwords)
    if show_summary:
        print_summary(updates)


def backup_existing_root_env() -> None:
    if not ROOT_ENV.exists() or ROOT_ENV.stat().st_size == 0:
        return
    backup_dir = ROOT_ENV.parent / ".runtime" / "local-setup" / "backups"
    backup_dir.mkdir(parents=True, exist_ok=True)
    stamp = datetime.now().strftime("%Y%m%d-%H%M%S")
    destination = backup_dir / f"root-env-{stamp}.bak"
    shutil.copyfile(ROOT_ENV, destination)
    os.chmod(destination, stat.S_IRUSR | stat.S_IWUSR)


def print_summary(updates: dict[str, str]) -> None:
    print("\nLocal environment files are ready. Generated secrets were not displayed.")
    print(f"  - {ROOT_ENV}")
    print("  - PostgreSQL, NATS and Grafana local infra env files under infra/")
    print("\nThis target only prepares environment files. Run `make local-setup` for the guided setup.")
    print("That command starts infrastructure, prepares database roles and schemas, starts Platform, creates project IDs, starts both projects, and verifies health.")
    providers = []
    if updates.get("GROVEHUB_GMAIL_CLIENT_ID"):
        providers.append("Gmail")
    if updates.get("GROVEHUB_OUTLOOK_CLIENT_ID"):
        providers.append("Outlook")
    print(f"Configured optional OAuth providers: {', '.join(providers) if providers else 'none'}.")
    print("Gmail Pub/Sub and SMTP remain optional and were not prompted for.")


def _workload_environment() -> dict[str, str]:
    school_private, _, _ = workload_keypair("school-platform")
    _, school_caller_public, _ = workload_keypair("school-local-caller")
    tool_private, _, _ = workload_keypair("internal-tool-platform")
    _, tool_caller_public, _ = workload_keypair("internal-tool-local-caller")
    return {
        "SCHOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY": school_private,
        "SCHOOL_INTEGRATION_WORKLOAD_AUDIENCE": "platform",
        "SCHOOL_INTEGRATION_WORKLOAD_ISSUER": "school",
        "SCHOOL_INTEGRATION_WORKLOAD_SUBJECT": "school-integration",
        "SCHOOL_INTEGRATION_WORKLOAD_KEY_ID": "local-school-integration",
        "SCHOOL_WORKLOAD_PUBLIC_KEY": school_caller_public,
        "SCHOOL_WORKLOAD_AUDIENCE": "school",
        "SCHOOL_WORKLOAD_KEY_ID": "local-school",
        "SCHOOL_WORKLOAD_ISSUER": "local-development",
        "SCHOOL_WORKLOAD_SUBJECT": "local-school",
        "INTERNAL_TOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY": tool_private,
        "INTERNAL_TOOL_INTEGRATION_WORKLOAD_AUDIENCE": "platform",
        "INTERNAL_TOOL_INTEGRATION_WORKLOAD_ISSUER": "internal-tool",
        "INTERNAL_TOOL_INTEGRATION_WORKLOAD_SUBJECT": "internal-tool-integration",
        "INTERNAL_TOOL_INTEGRATION_WORKLOAD_KEY_ID": "local-internal-tool-integration",
        "INTERNAL_TOOL_WORKLOAD_PUBLIC_KEY": tool_caller_public,
        "INTERNAL_TOOL_WORKLOAD_AUDIENCE": "internal-tool",
        "INTERNAL_TOOL_WORKLOAD_KEY_ID": "local-internal-tool",
        "INTERNAL_TOOL_WORKLOAD_ISSUER": "local-development",
        "INTERNAL_TOOL_WORKLOAD_SUBJECT": "local-internal-tool",
    }


def _registered_project_id(value: str) -> str:
    """Keep only a canonical UUID returned by Registry; never invent an ID."""
    if re.fullmatch(
        r"[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}",
        value,
    ):
        return value.lower()
    return ""
