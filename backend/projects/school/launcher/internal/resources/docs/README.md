# school launcher

Project-owned runtime composition and lifecycle.

## Integration workload

School now requires an independent `SCHOOL_INTEGRATION_WORKLOAD_{AUDIENCE,ISSUER,SUBJECT,KEY_ID,PRIVATE_KEY}` credential and the existing `SCHOOL_PLATFORM_PROJECT_ID`. The private key is raw base64url Ed25519 and must not overlap the Identity or static Audit key. Tenant calls resolve the opaque access proof through the Registry-backed Identity session-resolution client before signing. The OAuth callback uses the configured project and never resolves a browser session. No static Integration signer fallback exists. For local development, generate and apply `integration-grants.sql` after Registry migration 000007; the Platform gateway must also be cut over to Registry dispatch before Integration calls can succeed.
