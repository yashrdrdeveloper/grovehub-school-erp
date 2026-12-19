# Security boundaries

- Separate databases, runtime roles, migration roles, and credentials by GrooveHub project and environment.
- Keep Coolify and observability operator access restricted.
- If S3-compatible storage is used, scope credentials to a single purpose bucket and keep the endpoint private where possible.
- Rotate credentials through deployment secret settings; do not commit them.
- Keep service ports private and expose only approved HTTPS ingress.
- Validate provider TLS certificates. Never switch remote database settings to plaintext to work around CA errors.

