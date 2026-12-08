# Platform DTO Refactor Inventory

**Reviewed baseline:** `a4b7d333b08870e00cc82fb7291bde7203b39bed` on `refactor-next`  
**Inventory scope:** every maintained `internal/app/dto` Go file in the six Platform services, plus Integration provider-owned DTOs and Identity event-owned DTOs. The worktree contains the implementation recorded below; no public OpenAPI file or migration was changed.

## Counts and result

| Service | DTO package files | Result |
| --- | ---: | --- |
| Audit | 14 | Mapper-only `EntityInput` values moved to `mappers/<resource>/input`; request/response and trusted-scope contracts retained. |
| Foundation | 4 | Existing PATCH and contact/name behavior retained; `ResolvePerson.Email` annotation aligned with its existing `maxrunes=254` rule. `PhoneNumber` already had matching `@Size max=40`. |
| Identity | 22 | Request/response/path categories separated where mixed; invitation rendering content moved into the invitation service; unreferenced `registration.InvitationResult` removed. |
| Infrastructure | 1 | Broker `Message` and callback contract now live in its established public messaging client; the Core event alias and publish options remain stable. |
| Integration | 6 | Connection and mail resources use request/response/operation files; provider request/response DTOs remain provider-owned. Mail `Send` validation moved to an owner-local validator. |
| Registry | 14 | Response mapping moved out of DTOs into resource mappers; `GrantResponse` consolidated into `workload/response.go`. |
| **Total maintained service DTO files** | **61** | All six service DTO trees were read and their declarations/callers searched. |

Additional audited data contracts: three Integration provider DTO files (`providers/dto`, `providers/mailprovider/dto`) and two Identity audit event-policy DTO files. These are not HTTP DTO packages and remain in their current owners.

## File and declaration inventory

### Audit — 14 files

| Resource/files and declarations | Classification and verified consumers |
| --- | --- |
| `activity/operations.go` — `SearchRequest`; `request.go` — `Search`; `response.go` — `ActivityResponse`, `Page` | HTTP search wrapper/body and redacted activity response. Controller, request validator, mapper/query service, and public Audit activity client consume them. The `Scope` selector remains a request filter; policy scope is derived separately. |
| `projectactivity/operations.go` — `WriteRequest`, `SearchRequest`; `params.go` — `Params`; `request.go` — `Input`, `SearchInput`; `response.go` — `Response`, `SearchPage` | HTTP and typed service-client contracts. Controller and manual validator own ingress; the workload/project scope is verified before mapper use. The former `dto.EntityInput` was mapper-only and now lives in `mappers/projectactivity/input`. |
| `receipt/operations.go` — `WriteRequest`, `GetRequest`, `SearchRequest`; `params.go` — `Params`, `GetParams`; `request.go` — `Input`, `SearchInput`; `response.go` — `Response`, `SearchPage` | HTTP and typed client contracts. Controller authorization establishes project/tenant/workload scope; manual validators enforce UUID, bounded text, operation, time and pagination constraints. The former `dto.EntityInput` now lives in `mappers/receipt/input`. |
| `replay/request.go` — `Request`; `response.go` — `Result` | Trusted operator command/result used by replay service/command path, not raw HTTP body. Replay validator owns UUID, label and replay conditions. |
| `storage/response.go` — `StorageTable` | Operational database-wide estimated statistics projection consumed by Audit storage response path; intentionally not tenant data. |

### Foundation — 4 files

| Resource/files and declarations | Classification and verified consumers |
| --- | --- |
| `person/operations.go` — six endpoint wrappers; `params.go` — `PersonByGID`; `request.go` — `ContactValue`, `Contacts`, `PersonNames`, `CreatePerson`, `ResolvePerson`, `UpdatePerson`; `response.go` — contact/person projections and `PersonErrorMetadata` | HTTP and typed person client boundary. Controller, request pipeline, `validators/person`, mappers and person services consume these types. PATCH uses `coreannotation.Patch[T]`; omitted/null/value and contacts clear/replace semantics remain unchanged. Contact visibility remains controlled by response mappers. `ResolvePerson.Email` already had `validate:"notblank,maxrunes=254"`; its `@Size max=254` metadata now agrees with the same bound. |

### Identity — 22 files

| Resource/files and declarations | Classification and verified consumers |
| --- | --- |
| `account/operations.go` — `CreateRequest`, `SetupRequest`, `UpdateRequest`, `GetRequest`, `SearchRequest`, `RolesRequest`; `params.go` — `ByID`; `request.go` — `PersonNames`, `Create`, `Update`, `Setup`, `RoleAssignment`; `response.go` — `Account`, `InvitationStatus`, `CreateResult`, `SetupResult`, `SetupStatusResult`, `ResendResult`, `PersonProfile`, `Role` | Request, path, response and account client contracts. Controllers, account validator/services, mapper, and public account client consume them. `RoleAssignment` remains distinct from `accountrole.Replace`: the former is nested account create/update intent; the latter carries a separate expected assignment version. |
| `accountrole/operations.go` — `GetRequest`, `PreviewRequest`; `params.go` — `ByID`; `request.go` — `Replace`; `assignment.go` — shared `RoleVersion`; `response.go` — `Assignment`, `Preview` | Assignment endpoint/client contracts. Authorization and account-role validators/services consume them. `RoleVersion` remains one shared typed contract used inside preview and approval intent. |
| `approval/operations.go` — `GetRequest`, `SearchRequest`, `CountRequest`, `LifecycleRequest`, `PermissionRequest`, `AssignmentRequest`, `DecisionRequest`, `VersionRequest`; `params.go` — `ByID`; `request.go` — `LifecycleIntent`, `CreateLifecycle`, `Review`, `PermissionIntent`, `AssignmentIntent`, `CreatePermissions`, `CreateAssignment`, `DecisionBody`, `VersionBody`; `read.go` — `Summary`, `Detail`, `AuditEvent`, `Count` | Request and reviewer/read projections. Controllers, approval validators/services, policy and audit response code consume them. `IdempotencyKey` remains `json:"-"` and is sourced from trusted request metadata; decision/version concurrency and reviewer authorization remain in services. |
| `authentication/operations.go` — `LoginRequest`, `ForgotPasswordRequest`, `ResetPasswordRequest`, `ChangePasswordRequest`, `ReauthenticateRequest`, `EmptyRequest`; `request.go` — `Login`, `ForgotPassword`, `ResetPassword`, `ChangePassword`, `Reauthenticate`; `response.go` — `LoginResult`, `RefreshResult`, `StatusResult`, `AcceptedResult`, `GrantResult`, `SessionSummary`, `SessionsResult`, `RevocationResult`, `SessionRevokedResult` | HTTP request and response contracts. Authentication controller, strategy and service validators consume them. Opaque passwords/proofs are not trimmed or included in responses; issuance/cookie semantics remain unchanged. |
| `capability/response.go` — `Discovery`, `Permission`, `Catalog` | Authorization capability discovery response, populated by Identity-owned authorization/capability services. Dynamic `Actions` remains the established keyed discovery contract. |
| `invitation/delivery.go` — `Delivery` | Existing redacted SQL scan/public internal-client projection used by Identity mail reconciliation. It excludes addresses, bodies, tokens and request hashes. It remains here because the generated public client proxy consumes the established DTO alias. |
| `registration/request.go` — `ResendInvitation` | Registration command input consumed by registration controller/service. No response was needed: `registration.InvitationResult` had no callers and was removed. Account resend uses `account.ResendResult` in `account/response.go` with the existing JSON fields. |
| `role/operations.go` — `GetRequest`, `SearchRequest`, `PreviewRequest`, `CreateRequest`, `UpdateRequest`; `request.go` — `CreateDraft`, `UpdateMetadata`, `PreviewPermissions`; `response.go` — `Detail`, `PermissionSet`, `PermissionPreview` | Role and permission API/client boundary. Controller and Identity role validator/service own shape, authorization, approval, lifecycle, version and permission checks. Those domain checks remain manual. |

`invitation.Content` is no longer an API DTO: it is the encrypted rendering input consumed by the registration invitation codec/worker, now owned by `services/registration/operations/invitation`. The unreferenced `dto/invitation.Delivery` was checked against the repository/client; it is in fact a live public client projection, so it was retained with its redaction semantics.

### Infrastructure — 1 file

| File and declarations | Classification and verified consumers |
| --- | --- |
| `messaging/request.go` — `Event` alias to `coreevents.Event`, `PublishOptions` | Broker/outbox event and publish choice contract, not HTTP data. Event identity, payload, metadata and persistence choice remain unchanged. The alias avoids copying Core’s canonical transport-neutral event. |

`Message` and `Handler` are broker delivery behavior, not response DTOs. They now belong to `infrastructure/client/messaging`, the public typed messaging contract already identified in `messaging_contracts.md`; all internal subscription and NATS adapter consumers use that type. `MessageHandler` remains an alias for source compatibility. No delivery, ACK, retry, outbox or metadata behavior changed.

### Integration — 6 service DTO files, plus provider-owned types

| Resource/files and declarations | Classification and verified consumers |
| --- | --- |
| `connection/request.go` — `CreateConnection`, `ConfigureSystemMailSender`, `SystemMailRequest`; `response.go` — `Connection`, `ConnectionTest`, `OAuthStart`, `OAuthCompletion`, `Watch`, `SystemMailReceipt` | Protected HTTP and typed capability contracts. Controller, connection validator/service, provider workflow and public connection client consume them. System mail is an Integration typed provider-neutral capability and stays in the connection owner. Authorization, tenant derivation, UUID check, delivery idempotency, OAuth and credential encryption remain unchanged. |
| `mail/request.go` — `SearchRequest`; `operations.go` — `SearchHTTPRequest`; `response.go` — `Receipt`, `Report` | Workload-only reconciliation contract and generated HTTP operation wrapper. `client/mail` is the trusted typed caller; `client/mailreconciliation` and its controller form the authenticated HTTP boundary. `TenantID` is explicit caller input for this platform-level workload capability; the handler first requires a platform workload execution and the service validates tenant, limit and cursor. Tenant ownership was not inferred from JSON or changed. `ACCEPTED` continues to mean provider acceptance. |
| `provider/response.go` — `ProviderDetails` | Safe provider catalog response. It uses Integration-owned provider `Descriptor`/`Action` representations; provider SDK sessions/tokens are not included. |

Provider-specific types audited separately: `providers/dto/provider.go` (`Action`, `Capability`, `Descriptor`, internal credential-bearing `Session`); `providers/mailprovider/dto/mail.go` (`Send`, `Body`, `Attachment`, `AttachmentData`, `Message`, `Page`); `providers/mailprovider/dto/oauth.go` (`OAuthToken`). Provider OAuth tokens and session access tokens remain inside Integration provider workflows and are not public response DTOs. `Send.Validate` and its error/attachment limit moved unchanged to `providers/mailprovider/validators`; Gmail, Outlook and MIME callers plus the existing provider contract test use `ValidateSend`. This leaves DTOs as data declarations without validation behavior.

### Registry — 14 files

| Resource/files and declarations | Classification and verified consumers |
| --- | --- |
| `capability/operations.go` — `RegisterRequest`, `RegisterResponse`; `request.go` — `Definition`, `RegisterInput` | Registry workload capability registration contract, consumed by public client/controller/service and technical scope validation. Registration/authorization rules remain in Registry service. |
| `project/operations.go` — `GetRequest`, `CreateRequest`, `StatusRequest`; `params.go` — `Params`; `request.go` — `CreateInput`, `StatusInput`; `response.go` — `Response` | Project endpoint contract; controller, project validator/service and client consume these types. Entity-to-response conversion moved to `mappers/project`; DTO has no persistence import or mapping method. |
| `tenant/operations.go` — `GetRequest`, `CreateRequest`, `StatusRequest`; `params.go` — `Params`, `ProjectParams`; `request.go` — `CreateInput`, `StatusInput`; `response.go` — `Response` | Tenant endpoint contract. Ownership, ID and version checks stay in Registry validator/service. Entity-to-response conversion moved to `mappers/tenant`. |
| `workload/operations.go` — `CreateRequest`, `GetRequest`, `StatusRequest`, `KeyRequest`, `RevokeKeyRequest`, `GrantRequest`, `RevokeGrantRequest`; `params.go` — `Params`, `KeyParams`, `GrantParams`; `request.go` — `CreateInput`, `StatusInput`, `KeyInput`, `GrantInput`; `response.go` — `Response`, `GrantResponse` | Workload, key and grant contracts. Workload validator/service retain key encoding/validity, capability, scope/delegation and status/version checks. Entity-to-response conversion moved to `mappers/workload`; `GrantResponse` now resides in the existing response file with the `grantId` JSON contract unchanged. |

## Annotation and validation disposition

Foundation's `ResolvePerson.Email` received `@Size max=254`, exactly matching its existing `maxrunes=254` constraint. `PhoneNumber` already had `@Size max=40` matching `maxrunes=40`. Existing normalization/tag behavior and the generated annotation validation/build path were retained.

Manual validators remain intentionally authoritative where constraints are cross-field, business-owned, security-sensitive, normalization-sensitive or not semantically equivalent to a supported field directive: Identity password/recovery/role/approval/version/permission rules; Audit IDs, operation patterns, time bounds, verified scope and pagination; Registry codes, key material/validity, project/tenant state, scope/delegation; Integration provider selection, owner/tenant trust, OAuth and delivery reconciliation. Adding field annotations there would alter accepted whitespace, validation ordering or stable errors without exact parity. Infrastructure continues to validate the canonical event envelope through its messaging validator.

## Contract and safety comparison

- No route, HTTP method, status code, request JSON key, response JSON key, `omitempty`, pointer/null representation or public client method was intentionally changed. OpenAPI source files and migrations are unchanged.
- PATCH types and generated PATCH methods are unchanged. Existing first/last name non-null and contact/middle-name clear semantics are unchanged.
- Credential/secret-bearing DTOs remain request/provider-internal or excluded from response types; Identity approval idempotency keys remain excluded from JSON; provider tokens remain internal to Integration.
- Registry controllers now explicitly map entities into the same response fields. No entity is exposed from a DTO package.
- No generated code was hand-edited. Build/test regenerated and consumed the normal annotation overlay.

## Verification status

The initial baseline `make backend-build && make backend-test` passed on the clean baseline commit. After implementation, `make backend-build`, `make backend-test`, `make backend-lint`, School and Internal Tool build/test targets, and the dependency checks from Platform, Core, School and Internal Tool all passed. The first post-change full test run caught two Identity integration test imports still naming the old invitation content DTO; those test consumers were updated and the complete rerun passed.

Database ownership/schema did not change, so no repository/migration boundary was edited. The backend runner's available integration tests passed; no live catalog or production database was used.
