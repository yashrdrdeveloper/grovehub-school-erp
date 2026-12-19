import base64
import json
import os
import secrets
import shutil
import subprocess
import tempfile
from pathlib import Path
from urllib.parse import quote

from scripts.local.constants import PLATFORM_SERVICES, SETUP_ROOT


def local_secret() -> str:
    return secrets.token_hex(24)


def generated_value(current: str, placeholder: str = "replace-with") -> str:
    if not current or current.startswith(placeholder):
        return local_secret()
    return current


def base64_key_or_generate(current: str) -> str:
    try:
        decoded = base64.b64decode(current, validate=True)
        if len(decoded) == 32:
            return current
    except (ValueError, TypeError):
        pass
    return base64.b64encode(secrets.token_bytes(32)).decode("ascii")


def runtime_role_passwords() -> dict[str, str]:
    path = SETUP_ROOT / "platform-runtime-passwords.json"
    if path.exists():
        os.chmod(path, 0o600)
        data = json.loads(path.read_text(encoding="utf-8"))
        if all(name in data and len(data[name]) >= 32 for name in PLATFORM_SERVICES):
            return {name: data[name] for name in PLATFORM_SERVICES}
    data = {name: local_secret() for name in PLATFORM_SERVICES}
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")
    os.chmod(path, 0o600)
    return data


def workload_keypair(name: str) -> tuple[str, str, str]:
    """Return raw-url-base64 private/public keys plus a private-key file path."""
    key_dir = SETUP_ROOT / "keys"
    key_dir.mkdir(parents=True, exist_ok=True)
    private_path = key_dir / f"{name}.private"
    public_path = key_dir / f"{name}.public"
    if private_path.exists() and public_path.exists():
        private_key = private_path.read_text(encoding="utf-8").strip()
        public_key = public_path.read_text(encoding="utf-8").strip()
        try:
            private_raw = _decode_raw_url_base64(private_key)
            public_raw = _decode_raw_url_base64(public_key)
        except ValueError:
            private_raw, public_raw = b"", b""
        if len(private_raw) == 64 and len(public_raw) == 32 and private_raw[32:] == public_raw:
            os.chmod(private_path, 0o600)
            os.chmod(public_path, 0o600)
            return private_key, public_key, str(private_path)

    if shutil.which("openssl") is None:
        raise RuntimeError("OpenSSL is required to generate local workload keys.")
    with tempfile.TemporaryDirectory(prefix="grovehub-ed25519-") as temp_dir:
        key_file = Path(temp_dir) / "key.pem"
        subprocess.run(
            ["openssl", "genpkey", "-algorithm", "ED25519", "-out", str(key_file)],
            check=True,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
            text=True,
        )
        private_der = subprocess.check_output(
            ["openssl", "pkey", "-in", str(key_file), "-outform", "DER"],
            stderr=subprocess.PIPE,
        )
        public_der = subprocess.check_output(
            ["openssl", "pkey", "-in", str(key_file), "-pubout", "-outform", "DER"],
            stderr=subprocess.PIPE,
        )
    seed, public_raw = private_der[-32:], public_der[-32:]
    private_raw = seed + public_raw
    private_key = base64.urlsafe_b64encode(private_raw).decode("ascii").rstrip("=")
    public_key = base64.urlsafe_b64encode(public_raw).decode("ascii").rstrip("=")
    private_path.write_text(private_key + "\n", encoding="utf-8")
    public_path.write_text(public_key + "\n", encoding="utf-8")
    os.chmod(private_path, 0o600)
    os.chmod(public_path, 0o600)
    return private_key, public_key, str(private_path)


def _decode_raw_url_base64(value: str) -> bytes:
    return base64.urlsafe_b64decode(value + "=" * (-len(value) % 4))


def database_url(user: str, password: str, host_port: str, database: str) -> str:
    return (
        f"postgresql://{quote(user, safe='')}:{quote(password, safe='')}"
        f"@127.0.0.1:{host_port}/{quote(database, safe='')}?sslmode=disable"
    )
