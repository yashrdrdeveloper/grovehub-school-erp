# Platform workload configuration

Registry is authoritative for Foundation, Identity, Integration business routes, Registry management and all Audit routes. Use live grants for the exact PLATFORM, PROJECT or TENANT target and capability. The School application wraps restricted Platform routes; browser identity is independently verified for delegated tenant operations.

## Registry-only authorization

Static Platform workload grants and their configuration contract have been deleted. Provision live Registry grants only. The launcher and lifecycle fixtures compose the same Registry workload verifier. Only the Gmail webhook is authenticated outside Registry using its dedicated provider verifier.

## Registry Integration

School uses SCHOOL_PLATFORM_PROJECT_ID and the independent SCHOOL_INTEGRATION_WORKLOAD_AUDIENCE, SCHOOL_INTEGRATION_WORKLOAD_ISSUER, SCHOOL_INTEGRATION_WORKLOAD_SUBJECT, SCHOOL_INTEGRATION_WORKLOAD_KEY_ID and SCHOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY settings. The private key is raw base64url Ed25519, separate from Identity and Audit. Twelve tenant capabilities require delegation, an independently authenticated access proof and exact signed request method/URI. OAuth callback requires a nondelegating PROJECT grant integration.oauth.callback and consumes only state belonging to that project. State is checked against current tenant ownership and generation before provider exchange and activation; old unbound state requires restarting OAuth.

Internal Tool uses an independent workload with issuer and subject internal-tool, audience platform and the nondelegating PLATFORM grant internal.integration.catalog.read (migration 000008). The shared catalog route selects tenant authorization if an Identity proof header is present; failure never falls through to catalog mode. Proof-free catalog requests accept no cookies, project selector, query or body. No legacy catalog credentials are supported. Provision the public key and exact grant explicitly.

Internal Tool may also call `GET /platform/r/config` with the same workload identity after applying Registry migration 000015 and provisioning the nondelegating PLATFORM grant `internal.platform.service-configuration.read`. The restricted endpoint returns only the Launcher service names and bootstrap dependencies as a JSON array. It rejects browser cookies, Identity proofs, project selectors, query strings and ungranted workload credentials.

## Development provisioning

From backend/projects/school run `GOWORK=off go run ./cmd/workload-config NEW_DIRECTORY PROJECT_UUID TENANT_UUID` after creating the active project and tenant. Apply Registry migrations through 000010 and Integration migrations, then review and apply identity-grants.sql, integration-grants.sql and audit-grants.sql to the local Platform DB with psql ON_ERROR_STOP. Source school.env in School along with required database and service settings. Files are written in a new directory with mode 0600. Never commit private keys. Additional tenants require explicit grants. No static School credentials or platform.env are generated. Internal Tool catalog provisioning is separate.

## Tenant lifecycle

Tenant status and generation are checked through the local authoritative Registry. Disabled or unknown tenants and unavailable Registry deny access. Identity revokes older sessions in bounded batches; recovery/setup proofs retain their issued generation. Stale invitation delivery is suppressed and unavailable Registry checks remain retryable. Strict Identity requires a trusted HTTPS IDENTITY_SETUP_URL; IDENTITY_RBAC_MODE may be omitted or set to strict. Integration provider-token retrieval, refresh, actions, probe and watch operations recheck tenant status; disabled connections are paused, not disconnected. Already in-flight provider operations cannot be recalled and a status transition can race a distributed write. Pub/Sub consumers must handle duplicate hints. No cross-project database access or legacy authorization fallback is required.

Internal Tool catalog development provisioning is available from `backend/projects/internal-tool` via `GOWORK=off go run ./cmd/catalog-workload-config NEW_DIRECTORY INTERNAL_TOOL_PROJECT_UUID ENVIRONMENT_CODE TEMPLATE_UUID`. Review and apply the generated `catalog-grants.sql` after migration 000008; source `internal-tool.env` only in the Internal Tool process. Use an active independent Internal Tool project, not the School project. Only the non-delegating PLATFORM catalog grant is created. No SQL is automatically applied.

## Registry Audit search

School configures SCHOOL_AUDIT_WORKLOAD_{AUDIENCE,ISSUER,SUBJECT,KEY_ID,PRIVATE_KEY} and the same SCHOOL_PLATFORM_PROJECT_ID. Apply migration 000009 and grant audit.search at TENANT scope with delegation for each allowed tenant. The signed request is bound to POST /audit/restricted/search and the verified session tenant, and Identity RBAC still authorizes access; tenant-wide search requires AuditView. Static Audit search credentials are rejected. The former SCHOOL_WORKLOAD_* variables are retired. No static fallback is used.

## Mail reconciliation

Migration 000010 registers integration.mail.reconciliation.read at PLATFORM scope. Provision a dedicated Registry workload with no project association and independent Ed25519 key, plus the exact nondelegating grant. The HTTP caller signs POST /integrations/restricted/mail/reconciliation/search with PLATFORM target claims. No project workload, browser proof or static credential can authorize this cross-tenant diagnostic endpoint. The local DB-name-verified identity-mail-reconcile operator command is separate and unchanged. The generated HTTP client still requires the caller to supply an authenticated transport.
