from getpass import getpass


def oauth_credentials(provider: str, console_steps: tuple[str, ...], current_id: str, current_secret: str) -> tuple[str, str]:
    if current_id.lower() in {"your-client-id", "replace-with-client-id", "client-id"}:
        current_id = ""
    if current_secret.lower() in {"your-client-secret", "replace-with-client-secret", "client-secret"}:
        current_secret = ""
    print(f"\nOptional {provider} OAuth setup. Press Enter at the client ID to skip/keep existing values.")
    for step in console_steps:
        print(f"  - {step}")
    client_id = input(f"{provider} client ID [{current_id or 'not configured'}]: ").strip()
    if client_id == "-":
        return "", ""
    if not client_id:
        return current_id, current_secret
    secret = getpass(f"{provider} client secret (input is hidden; Enter keeps current): ")
    if not secret and (client_id != current_id or not current_secret):
        raise ValueError(f"A new {provider} client ID needs its matching client secret.")
    return client_id, current_secret if not secret else secret
