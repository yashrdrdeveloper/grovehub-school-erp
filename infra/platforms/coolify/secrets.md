# Coolify secrets

- Store database URLs, migration credentials, NATS credentials, optional S3-compatible storage keys, TLS private keys, and workload signing keys only in the appropriate Coolify runtime/release secret settings. Filesystem backup paths are operator configuration, not application secrets.
- Use separate staging and production credentials and scopes.
- Give runtime roles only application permissions. Supply migration credentials only to the controlled migration operation.
- Never reuse a database password across projects or environments.
- Do not expose secrets to frontend build arguments, browser bundles, artifact manifests, or logs.
- Document secret names and rotation procedures without recording secret values.

