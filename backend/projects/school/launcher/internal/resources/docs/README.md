# school launcher

Project-owned runtime composition and lifecycle.

## Integration workload

School now requires an independent `SCHOOL_INTEGRATION_WORKLOAD_{AUDIENCE,ISSUER,SUBJECT,KEY_ID,PRIVATE_KEY}` credential and the existing `SCHOOL_PLATFORM_PROJECT_ID`. The private key is raw base64url Ed25519 and must not overlap the Identity or Audit key. Tenant calls resolve the opaque access proof through the Registry-backed Identity session-resolution client before signing. The OAuth callback uses the configured project and never resolves a browser session. No static Integration signer fallback exists. For local development, generate and apply `integration-grants.sql` after Registry migration 000007; the Platform gateway uses Registry dispatch.

School Audit search requires independent SCHOOL_AUDIT_WORKLOAD_{AUDIENCE,ISSUER,SUBJECT,KEY_ID,PRIVATE_KEY} settings. Apply audit-grants.sql after Registry migration 000009. No SCHOOL_WORKLOAD_* fallback exists. The same Identity session resolver supplies the tenant signing target; Platform separately verifies it and enforces Audit permissions.
