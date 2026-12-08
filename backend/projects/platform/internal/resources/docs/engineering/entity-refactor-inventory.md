# Platform Entity Refactor Inventory

Reviewed against baseline `324457ac5` on `refactor-next`. This inventory records the final entity package files after the refactor, their persistence classification, and material decisions. The repository has no live PostgreSQL client or authorized disposable Platform database available in this environment, so runtime catalog comparison was not performed; mappings were checked against the committed migration history and repository projections.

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
| Identity | `services/identity/internal/app/entity/approval_request.go` | ORM model | `identity.approval_requests`; names, text widths, numeric types and nullable fields aligned to migration. |
| Identity | `services/identity/internal/app/entity/credential.go` | ORM model | `identity.password_credentials`; password hash excluded from JSON serialization. |
| Identity | `services/identity/internal/app/entity/invitation.go` | ORM model | Invitation persistence mapping; ciphertext and nonce are bytea-backed and excluded from JSON serialization. |
| Identity | `services/identity/internal/app/entity/password_token.go` | ORM model | `identity.password_tokens`; token purpose moved to `constants/authentication`; token hash excluded from JSON serialization. |
| Identity | `services/identity/internal/app/entity/role.go` | ORM model | `identity.roles`; `RoleStatus` now belongs to `constants/domain`. |
| Identity | `services/identity/internal/app/entity/session.go` | ORM model | `identity.sessions`; nullable `user_agent` is represented as `*string`; secret hashes excluded from JSON serialization. |
| Infrastructure | `services/infrastructure/internal/app/entity/messaging.go` | ORM model | `infrastructure.messaging`; `MessagingStatus` moved to `constants/domain`. |
| Integration | `services/integration/internal/app/entity/connection.go` | ORM model | `integration.connections`; column mappings match migrations. Removed simple GORM index hints that did not represent the migration's composite/predicate indexes. |
| Integration | `services/integration/internal/app/entity/connection_test_record.go` | ORM model | `integration.connection_tests`; renamed from ambiguous `test.go`; explicit text type and no false single-column index hint. |
| Integration | `services/integration/internal/app/entity/oauth.go` | ORM model | `integration.oauth_states`; separated from credential model; state hash excluded from JSON serialization. |
| Integration | `services/integration/internal/app/entity/oauth_credential.go` | ORM model | `integration.oauth_credentials`; separated from state model; ciphertext excluded from JSON serialization. |
| Integration | `services/integration/internal/app/entity/webhook_subscription.go` | ORM model | `integration.webhook_subscriptions`; renamed from generic `webhook.go`; removed unused in-memory Connection association (no preload/association consumer exists). |
| Registry | `services/registry/internal/app/entity/project.go` | ORM model | `registry.projects`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/tenant.go` | ORM model | `registry.tenants`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/workload.go` | ORM model | `registry.workloads`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/workload_grant.go` | ORM model | `registry.workload_grants`; existing mapping retained. |
| Registry | `services/registry/internal/app/entity/workload_key.go` | ORM model | `registry.workload_keys`; explicit `key_id` column, text type and primary-key declaration. |

## SQL-managed and derived data

- `registry.capabilities` is not an ORM entity. The registration command value is now `repository/capability.Registration`, which describes SQL-managed input and is used by Registry's repository/service contract.
- Identity has other migration-managed tables (including account-role, approval-step/decision, audit, provisioning receipt and mail tables) without corresponding entity types. Repository inspection showed these are accessed with explicit SQL or specialized repository projections; no ORM model was added merely to mirror a table.
- Integration mail sender/delivery tables likewise remain SQL/repository-owned and have no entity model because current access is through explicit SQL.
- Generated annotation sources were regenerated by build/test commands and were not hand-edited.

## Change summary

- Moved closed Foundation contact/person, Infrastructure messaging, and Identity account/role/token-purpose values out of entity implementation files into existing service-owned conceptual constants packages; updated their callers.
- Added explicit migration-aligned Audit mappings and corrected the Registry workload-key mapping.
- Made Identity nullable session user-agent representation match the nullable migration column and protected credential/token/session/invitation secret fields from accidental JSON serialization.
- Split Integration OAuth persistence models, clarified entity filenames, corrected Connection/ConnectionTest index metadata, and protected OAuth secrets from JSON serialization.
- Moved Registry's SQL registration input out of the ORM entity package.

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
