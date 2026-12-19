import base64
import json
import os
import subprocess
import sys
import tempfile
import time
from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Optional
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

from scripts.local.constants import REPO_ROOT, ROOT_ENV, SETUP_ROOT
from scripts.local.helpers.credentials import workload_keypair
from scripts.local.helpers.env_file import read_values, write_values
from scripts.local.helpers.infrastructure import set_registry_bootstrap_permissions
from scripts.local.helpers.services import reload_edge_gateway_scope

OPERATOR_ISSUER = "local-operator"
OPERATOR_SUBJECT = "local-operator"
OPERATOR_KEY_ID = "local-platform-operator"
PROJECTS = (
    ("SCHOOL_PLATFORM_PROJECT_ID", "SCHOOL_PLATFORM_TENANT_ID", "SCHOOL_TENANT_EXTERNAL_REFERENCE", "school", "School"),
    ("INTERNAL_TOOL_PLATFORM_PROJECT_ID", "INTERNAL_TOOL_PLATFORM_TENANT_ID", "INTERNAL_TOOL_TENANT_EXTERNAL_REFERENCE", "internal-tool", "Internal Tool"),
)


def provision_projects() -> dict[str, str]:
    values = read_values(ROOT_ENV)
    origin = values.get("SCHOOL_PLATFORM_URL", "http://127.0.0.1:8001").rstrip("/")
    if not origin.startswith(("http://127.0.0.1:", "http://localhost:")):
        raise RuntimeError("Local Registry setup only permits a loopback Platform URL")
    private_key, public_key, _ = workload_keypair("platform-local-operator")
    workload_id = _bootstrap_operator(values, public_key)
    audience = values.get("PLATFORM_REGISTRY_AUDIENCE", "")
    if not audience:
        raise RuntimeError("PLATFORM_REGISTRY_AUDIENCE is required in the root .env")

    result = dict(values)
    for environment_key, tenant_key, reference_key, code, name in PROJECTS:
        project_id = result.get(environment_key, "")
        created_version = None
        if not project_id:
            response = _request(
                origin, private_key, audience, "POST", "/registry/restricted/projects",
                "registry.project.create", "PLATFORM", {"code": code, "name": name},
            )
            created_data = _data(response)
            project_id = created_data.get("projectId", "")
            created_version = created_data.get("version")
            if not project_id:
                raise RuntimeError(f"Registry did not return a projectId for {name}")
            result[environment_key] = project_id
            write_values(ROOT_ENV, {environment_key: project_id})
            print(f"Created {name} Registry project: {project_id}")

        _ensure_project_grant(origin, private_key, audience, workload_id, project_id, "registry.project.read")
        _ensure_project_grant(origin, private_key, audience, workload_id, project_id, "registry.project.status")
        _ensure_project_grant(origin, private_key, audience, workload_id, project_id, "registry.tenant.create")
        if created_version is not None:
            _request(
                origin, private_key, audience, "PATCH", f"/registry/restricted/projects/{project_id}/status",
                "registry.project.status", "PROJECT",
                {"expectedVersion": created_version, "status": "ACTIVE"}, project_id,
            )
            print(f"Activated {name} Registry project")
        else:
            current = _request(
                origin, private_key, audience, "GET", f"/registry/restricted/projects/{project_id}",
                "registry.project.read", "PROJECT", None, project_id,
            )
            data = _data(current)
            if data.get("status") != "ACTIVE":
                _request(
                    origin, private_key, audience, "PATCH", f"/registry/restricted/projects/{project_id}/status",
                    "registry.project.status", "PROJECT",
                    {"expectedVersion": data["version"], "status": "ACTIVE"}, project_id,
                )
                print(f"Activated {name} Registry project")

        external_reference = result.get(reference_key, "").strip()
        while not external_reference:
            example = "your-school-code" if code == "school" else "your-internal-tenant-reference"
            if not sys.stdin.isatty():
                raise RuntimeError(
                    f"Set {reference_key} in .env or run make project-onboard in an interactive terminal"
                )
            external_reference = input(
                f"{name} tenant external reference (stable code, e.g. {example}): "
            ).strip()
        if len(external_reference) > 128:
            raise RuntimeError(f"{name} tenant external reference must be at most 128 characters")
        if result.get(reference_key) != external_reference:
            result[reference_key] = external_reference
            write_values(ROOT_ENV, {reference_key: external_reference})

        tenant_response = _request(
            origin, private_key, audience, "POST", f"/registry/restricted/projects/{project_id}/tenants",
            "registry.tenant.create", "PROJECT", {"externalReference": external_reference}, project_id,
        )
        tenant = _data(tenant_response)
        tenant_id = tenant.get("tenantId", "")
        if not tenant_id:
            raise RuntimeError(f"Registry did not return a tenantId for {name}")
        result[tenant_key] = tenant_id
        write_values(ROOT_ENV, {tenant_key: tenant_id})
        _ensure_tenant_grant(origin, private_key, audience, workload_id, project_id, tenant_id)
        if tenant.get("status") != "ACTIVE":
            _request(
                origin, private_key, audience, "PATCH",
                f"/registry/restricted/projects/{project_id}/tenants/{tenant_id}/status",
                "registry.tenant.status", "TENANT",
                {"expectedVersion": tenant["version"], "status": "ACTIVE"}, project_id, tenant_id,
            )
            print(f"Created and activated {name} Registry tenant: {tenant_id}")
        else:
            print(f"{name} Registry tenant is active: {tenant_id}")
        if code == "school":
            _ensure_school_integration_workload(
                origin, private_key, audience, workload_id, project_id,
            )
    reload_edge_gateway_scope()
    return {key: result[key] for key, _, _, _, _ in PROJECTS}


def _bootstrap_operator(values: dict[str, str], public_key: str) -> str:
    state_path = SETUP_ROOT / "registry-operator.json"
    if state_path.exists():
        state = json.loads(state_path.read_text(encoding="utf-8"))
        workload_id = state.get("workloadId", "")
        if workload_id:
            return workload_id

    generated = subprocess.run(
        ["bash", "scripts/backend/generation/annotations.sh"],
        cwd=REPO_ROOT, check=False,
    )
    if generated.returncode != 0:
        raise RuntimeError("Platform annotation generation failed before Registry bootstrap")

    now = datetime.now(timezone.utc)
    valid_from = (now - timedelta(minutes=1)).isoformat(timespec="seconds").replace("+00:00", "Z")
    valid_until = (now + timedelta(days=365)).isoformat(timespec="seconds").replace("+00:00", "Z")
    command = [
        "go", "run", "-overlay=.generated/overlay.json", "./cmd", "registry-bootstrap-admin",
        "--issuer", OPERATOR_ISSUER, "--subject", OPERATOR_SUBJECT, "--key-id", OPERATOR_KEY_ID,
        "--public-key", public_key, "--valid-from", valid_from, "--valid-until", valid_until,
    ]
    environment = {**os.environ, **values, "GOWORK": "off"}
    set_registry_bootstrap_permissions(True)
    try:
        result = subprocess.run(
            command, cwd=REPO_ROOT / "backend/projects/platform", env=environment,
            check=True, capture_output=True, text=True,
        )
    except subprocess.CalledProcessError as error:
        diagnostic = (error.stderr or error.stdout or "").strip().splitlines()
        detail = diagnostic[-1] if diagnostic else "no command diagnostic"
        raise RuntimeError(
            "Could not bootstrap the first Registry operator. If Registry was already initialized, "
            "the saved local operator state/key is required; this setup will not replace it. " + detail
        ) from error
    finally:
        set_registry_bootstrap_permissions(False)

    workload_id = result.stdout.strip().splitlines()[-1] if result.stdout.strip() else ""
    if not workload_id:
        raise RuntimeError("Registry bootstrap returned no operator workload ID")
    state_path.parent.mkdir(parents=True, exist_ok=True)
    state_path.write_text(json.dumps({"workloadId": workload_id, "keyId": OPERATOR_KEY_ID}, indent=2) + "\n")
    os.chmod(state_path, 0o600)
    print("Initialized the local Registry operator workload")
    _wait_for_new_grant()
    return workload_id


def _ensure_school_integration_workload(
    origin: str, operator_key: str, audience: str, operator_id: str, project_id: str,
) -> None:
    """Register School Integration's signing key and its project-scoped login grants."""
    state_path = SETUP_ROOT / "service-workloads.json"
    state = json.loads(state_path.read_text(encoding="utf-8")) if state_path.exists() else {}
    saved = state.get("school-integration", {})
    workload_id = saved.get("workloadId", "") if saved.get("projectId") == project_id else ""
    if workload_id:
        try:
            current = _data(_request(
                origin, operator_key, audience, "GET", f"/registry/restricted/workloads/{workload_id}",
                "registry.workload.read", "PLATFORM", None,
            ))
        except RuntimeError as error:
            if "HTTP 404" not in str(error):
                raise
            workload_id = ""
            current = {}
    else:
        current = {}
    if not workload_id:
        created = _request(
            origin, operator_key, audience, "POST", "/registry/restricted/workloads",
            "registry.workload.create", "PLATFORM",
            {"projectId": project_id, "issuer": "school", "subject": "school-integration"},
        )
        workload_id = _data(created).get("workloadId", "")
        if not workload_id:
            raise RuntimeError("Registry did not return the School Integration workload ID")
        state["school-integration"] = {"projectId": project_id, "workloadId": workload_id}
        state_path.parent.mkdir(parents=True, exist_ok=True)
        state_path.write_text(json.dumps(state, indent=2) + "\n", encoding="utf-8")
        os.chmod(state_path, 0o600)
        current = _data(_request(
            origin, operator_key, audience, "GET", f"/registry/restricted/workloads/{workload_id}",
            "registry.workload.read", "PLATFORM", None,
        ))

    if current.get("status") != "ACTIVE":
        _request(
            origin, operator_key, audience, "PATCH", f"/registry/restricted/workloads/{workload_id}/status",
            "registry.workload.status", "PLATFORM",
            {"expectedVersion": current.get("version", 0), "status": "ACTIVE"},
        )

    _, public_key, _ = workload_keypair("school-platform")
    now = datetime.now(timezone.utc)
    key_path = f"/registry/restricted/workloads/{workload_id}/keys"
    try:
        _request(
            origin, operator_key, audience, "POST", key_path,
            "registry.key.register", "PLATFORM",
            {
                "keyId": "local-school-integration",
                "publicKey": public_key,
                "validFrom": (now - timedelta(minutes=1)).isoformat(timespec="seconds").replace("+00:00", "Z"),
                "validUntil": (now + timedelta(days=365)).isoformat(timespec="seconds").replace("+00:00", "Z"),
            },
        )
    except RuntimeError as error:
        if "HTTP 409" not in str(error):
            raise

    for capability in ("identity.auth.login", "identity.auth.session.resolve"):
        _ensure_project_grant(origin, operator_key, audience, workload_id, project_id, capability)


def _ensure_project_grant(origin: str, private_key: str, audience: str, workload_id: str, project_id: str, capability: str) -> None:
    path = f"/registry/restricted/workloads/{workload_id}/grants"
    try:
        _request(
            origin, private_key, audience, "POST", path,
            "registry.grant.create", "PLATFORM",
            {"scope": "PROJECT", "targetProjectId": project_id, "capability": capability, "allowDelegation": False},
        )
        _wait_for_new_grant()
    except RuntimeError as error:
        if "HTTP 409" not in str(error):
            raise


def _ensure_tenant_grant(origin: str, private_key: str, audience: str, workload_id: str,
                         project_id: str, tenant_id: str) -> None:
    path = f"/registry/restricted/workloads/{workload_id}/grants"
    try:
        _request(
            origin, private_key, audience, "POST", path,
            "registry.grant.create", "PLATFORM",
            {"scope": "TENANT", "targetProjectId": project_id, "targetTenantId": tenant_id,
             "capability": "registry.tenant.status", "allowDelegation": False},
        )
        _wait_for_new_grant()
    except RuntimeError as error:
        if "HTTP 409" not in str(error):
            raise


def _wait_for_new_grant() -> None:
    # Workload credentials carry second-precision iat, while Registry stores
    # grant creation timestamps with sub-second precision and rejects earlier iat.
    remaining = int(time.time()) + 1 - time.time()
    time.sleep(max(0.0, remaining) + 0.05)


def _request(origin: str, private_key: str, audience: str, method: str, path: str,
             capability: str, target_scope: str, body: Optional[dict], project_id: str = "",
             tenant_id: str = "") -> dict:
    token = _credential(private_key, audience, method, path, capability, target_scope, project_id, tenant_id)
    payload = None if body is None else json.dumps(body, separators=(",", ":")).encode("utf-8")
    headers = {"Authorization": f"Bearer {token}", "Accept": "application/json"}
    if payload is not None:
        headers["Content-Type"] = "application/json"
    request = Request(origin + path, data=payload, headers=headers, method=method)
    try:
        with urlopen(request, timeout=10) as response:
            body = response.read()
            return json.loads(body) if body else {}
    except HTTPError as error:
        detail = error.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"Registry {method} {path} returned HTTP {error.code}: {detail}") from error
    except URLError as error:
        raise RuntimeError(f"Registry is not reachable at {origin}: {error.reason}") from error


def _credential(private_key: str, audience: str, method: str, path: str,
                capability: str, target_scope: str, project_id: str, tenant_id: str = "") -> str:
    issued = int(time.time())
    claims = {
        "iss": OPERATOR_ISSUER,
        "sub": OPERATOR_SUBJECT,
        "aud": audience,
        "iat": issued,
        "exp": issued + 60,
        "scopes": [capability],
        "targetScope": target_scope,
        "method": method,
        "uri": path,
    }
    if project_id:
        claims["targetProject"] = project_id
    if tenant_id:
        claims["targetTenant"] = tenant_id
    encoded = base64.urlsafe_b64encode(json.dumps(claims, separators=(",", ":")).encode()).decode().rstrip("=")
    body = f"ghw1.{OPERATOR_KEY_ID}.{encoded}"
    raw = base64.urlsafe_b64decode(private_key + "=" * (-len(private_key) % 4))
    if len(raw) != 64:
        raise RuntimeError("Saved local Registry operator private key has an invalid format")
    with tempfile.TemporaryDirectory(prefix="grovehub-registry-sign-") as directory:
        root = Path(directory)
        der = root / "key.der"
        pem = root / "key.pem"
        message = root / "message"
        signature = root / "signature"
        der.write_bytes(bytes.fromhex("302e020100300506032b657004220420") + raw[:32])
        message.write_bytes(body.encode())
        subprocess.run(["openssl", "pkey", "-inform", "DER", "-in", str(der), "-out", str(pem)], check=True, capture_output=True)
        subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", str(pem), "-in", str(message), "-out", str(signature)], check=True, capture_output=True)
        signed = base64.urlsafe_b64encode(signature.read_bytes()).decode().rstrip("=")
    return f"{body}.{signed}"


def _data(response: dict) -> dict:
    if response.get("success") is not True or not isinstance(response.get("data"), dict):
        raise RuntimeError("Registry returned an invalid success response")
    return response["data"]
