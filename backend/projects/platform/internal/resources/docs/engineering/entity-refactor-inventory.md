# Platform Entity Refactor Inventory

Original entity-phase inventory baseline: `324457ac5`. Entity-first repository baseline: `2f65cbb868b381096cd2a3cbeefcaf7c30207683` on `refactor-next`. This document is retained as the model mapping inventory; repository ownership is tracked in `repository-refactor-inventory.md`. A live PostgreSQL catalog comparison is unavailable because no disposable Platform DSNs are configured.

## File-level inventory

| Service | File | Classification | Persistence mapping / finding |
| --- | --- | --- | --- |
| Audit | `services/audit/internal/app/entity/activity.go` | ORM model | `audit.activities`; explicit SQL column names and types, including tenant text and subject account ID. |
| Audit | `services/audit/internal/app/entity/event_receipt.go` | ORM model | `audit.event_receipts`; composite receipt identity and exact migration types. |
| Audit | `services/audit/internal/app/entity/mutation_receipt.go` | ORM model | `audit.mutation_receipts`; UUID tenant and fixed-width digest mappings match migrations. |
| Audit | `services/audit/internal/app/entity/project_activity.go` | ORM/read projection | `audit.project_activities`; mapped fields match the repository's explicit insert/scan projection. `ingested_at` is server-generated and intentionally absent from that projection/model. |
| Audit | `services/audit/internal/app/entity/rejected_event.go` | ORM model | `audit.rejected_events`; explicit names, lengths, nullability and JSONB payload. |
| Audit | `services/audit/internal/app/entity/replay_run.go` | ORM model | `audit.replay_runs`; explicit migration-aligned columns. |
| Foundation | `services/foundation/internal/app/entity/contact.go` | ORM model | `foundation.person_contacts`; `ContactType` now belongs to `constants/domain`. |
| Foundation | `services/foundation/internal/app/entity/contact_identity.go` | Value object | Contact identity used by service/repository logic; not a separate table. Type uses the domain-owned contact type. |
| Foundation | `services/foundation/internal/app/entity/person.go` | ORM model | `foundation.persons`; `PersonStatus` now belongs to `constants/domain`. |
| Identity | `services/identity/internal/app/entity/account.go` | ORM/query model | `identity.accounts`; migration-backed fields map explicitly. `PrimaryRoleID` and `SecondaryRoleIDs` remain read-only query-derived projections. |
| Identity | `services/identity/internal/app/entity/account_role.go` | ORM model | `identity.account_roles`; assignment type and scoped composite key map to the existing migration. |
| Identity | `services/identity/internal/app/entity/approval_request.go` | ORM model | `identity.approval_requests`; names, text widths, numeric types and nullable fields aligned to migration. |
| Identity | `services/identity/internal/app/entity/approval_request_step.go` | ORM model | `identity.approval_request_steps`; request/step key and reviewer fields match the existing table. |
| Identity | `services/identity/internal/app/entity/approval_decision.go` | ORM model | `identity.approval_decisions`; immutable decision fields map to existing schema. |
| Identity | `services/identity/internal/app/entity/approval_policy.go` | ORM model | `identity.approval_policies`; tenant/request-type policy key and revision state map to existing schema. |
| Identity | `services/identity/internal/app/entity/approval_policy_step.go` | ORM model | `identity.approval_policy_steps`; reviewer permission/role mapping matches the existing schema. |
| Identity | `services/identity/internal/app/entity/approval_policy_receipt.go` | ORM model | `identity.approval_policy_receipts`; JSON result and request fingerprint map to existing schema. |
| Identity | `services/identity/internal/app/entity/feature.go` | ORM model | `identity.features`; catalog and activation fields map to existing schema. |
| Identity | `services/identity/internal/app/entity/permission.go` | ORM model | `identity.permissions`; feature binding and activation fields map to existing schema. |
| Identity | `services/identity/internal/app/entity/tenant_feature.go` | ORM model | `identity.tenant_features`; tenant/feature composite identity and version map to existing schema. |
| Identity | `services/identity/internal/app/entity/credential.go` | ORM model | `identity.password_credentials`; password hash excluded from JSON serialization. |
| Identity | `services/identity/internal/app/entity/invitation.go` | ORM model | Invitation persistence mapping; ciphertext and nonce are bytea-backed and excluded from JSON serialization. |
| Identity | `services/identity/internal/app/entity/password_token.go` | ORM model | `identity.password_tokens`; token purpose moved to `constants/authentication`; token hash excluded from JSON serialization. |
| Identity | `services/identity/internal/app/entity/role.go` | ORM model | `identity.roles`; `RoleStatus` now belongs to `constants/domain`. |
| Identity | `services/identity/internal/app/entity/role_persona.go` | ORM model | `identity.role_personas`; RolePersona writes have a separate repository; Role metadata operations coordinate the two entities. |
| Identity | `services/identity/internal/app/entity/role_permission.go` | ORM model | `identity.role_permissions`; the model is schema-backed, but Role still has a cross-table write path that remains to be extracted. |
| Identity | `services/identity/internal/app/entity/registration_receipt.go` | ORM model | `identity.registration_receipts`; separate entity repository owns receipt persistence and preserves idempotency conflict identity. |
| Identity | `services/identity/internal/app/entity/tenant_rbac_provision_receipt.go` | ORM model | `identity.tenant_rbac_provision_receipts`; schema-backed model exists; workflow repository still writes it. |
| Identity | `services/identity/internal/app/entity/project_permission_provision_receipt.go` | ORM model | `identity.project_permission_provision_receipts`; schema-backed model exists; workflow repository still writes it. |
| Identity | `services/identity/internal/app/entity/session.go` | ORM model | `identity.sessions`; nullable `user_agent` is represented as `*string`; secret hashes excluded from JSON serialization. |
| Infrastructure | `services/infrastructure/internal/app/entity/messaging.go` | ORM model | `infrastructure.messaging`; `MessagingStatus` moved to `constants/domain`. |
| Integration | `services/integration/internal/app/entity/connection.go` | ORM model | `integration.connections`; column mappings match migrations. Removed simple GORM index hints that did not represent the migration's composite/predicate indexes. |
| Integration | `services/integration/internal/app/entity/mail_delivery.go` | ORM model | `integration.mail_deliveries`; delivery ID, request digest, state and timestamps match existing migration columns. |
| Integration | `services/integration/internal/app/entity/system_mail_sender.go` | ORM model | `integration.system_mail_senders`; tenant key, connection reference and update time match existing migration columns. |
| Integration | `services/integration/internal/app/entity/connection_test_record.go` | ORM model | `integration.connection_tests`; renamed from ambiguous `test.go`; explicit text type and no false single-column index hint. |
| Integration | `services/integration/internal/app/entity/oauth.go` | ORM model | `integration.oauth_states`; separated from credential model; state hash excluded from JSON serialization. |
| Integration | `services/integration/internal/app/entity/oauth_credential.go` | ORM model | `integration.oauth_credentials`; separated from state model; ciphertext excluded from JSON serialization. |
| Integration | `services/integration/internal/app/entity/webhook_subscription.go` | ORM model | `integration.webhook_subscriptions`; renamed from generic `webhook.go`; removed unused in-memory Connection association (no preload/association consumer exists). |
| Registry | `services/registry/internal/app/entity/project.go` | ORM model | `registry.projects`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/capability.go` | ORM model | `registry.capabilities`; code/scope key and optional registering workload map to existing schema. |
| Registry | `services/registry/internal/app/entity/tenant.go` | ORM model | `registry.tenants`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/workload.go` | ORM model | `registry.workloads`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/workload_grant.go` | ORM model | `registry.workload_grants`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/workload_key.go` | ORM model | `registry.workload_keys`; explicit `key_id` column, text type and primary-key declaration. |

## SQL-managed and derived data

- The two Identity password setup tables remain in migration history but have no current application SQL persistence operation; they are deliberately classified as unused rather than given fabricated repository methods.
- Schema-backed models now cover 43 of the 45 effective UP-migration tables. The two uncovered tables are the unused Identity password setup tables. A model does not yet imply a matching entity-only repository; the repository ownership gaps and foreign-table write paths are recorded in the main repository inventory.
- Generated annotation sources were regenerated by build/test commands and were not hand-edited.

## Change summary

- Moved closed Foundation contact/person, Infrastructure messaging, and Identity account/role/token-purpose values out of entity implementation files into existing service-owned conceptual constants packages; updated their callers.
- Added explicit migration-aligned Audit mappings and corrected the Registry workload-key mapping.
- Made Identity nullable session user-agent representation match the nullable migration column and protected credential/token/session/invitation secret fields from accidental JSON serialization.
- Split Integration OAuth persistence models, clarified entity filenames, corrected Connection/ConnectionTest index metadata, and protected OAuth secrets from JSON serialization.
- Moved Registry's SQL registration input out of the ORM entity package.
- Added exact-schema model types for migration-backed Identity relation/catalog/receipt rows, Integration mail delivery/sender rows, and Registry capabilities.

## Verification

Passed on this worktree:

- `make backend-build`
- `make backend-test`
- `make backend-lint` (formatting, Platform import boundaries, Identity architecture)
- `backend/deployment/check-project-dependencies.sh` from `backend/projects/platform`
- `backend/deployment/check-project-dependencies.sh` from `backend/libs/core`
- Targeted Identity and Integration entity serialization tests
- `git diff --check`

The repository's existing integration/database tests were included in `make backend-test`; no live database catalog inspection was possible because no authorized disposable Platform database or PostgreSQL client is available. No migration/schema change was made.
