# Platform Validator Refactor Inventory

**Branch:** `refactor-next`
**Starting commit:** `8192730628ec62ba75699308493a5baffbba16d5`
**Status:** implementation and verification complete for the Validator phase. Mapper work remains a separate phase.

## Implementation evidence

Every resource validator keeps the established contract-only root, `impl/` rule assembly, `helpers/` callbacks and resource-owned `constants/`. Operation validators use `coreannotation.ValidationRules[T]`; explicit type-changing conversions and domain checks that cannot be expressed as same-type rules remain in their owning service.

| Service / area | Implementation and call-site evidence |
| --- | --- |
| Identity Authentication | Added `validators/authentication/{authentication.go,impl/authentication.go,helpers/operations.go}`. Login normalizes the identifier before validation and preserves the existing invalid-credentials error identity. Forgot normalizes email and retains the anti-enumeration behavior for malformed addresses. Credential, reset-token, proof, session and refresh policies remain at their existing credential/token service boundaries. |
| Identity Registration / Account | Registration processes the Account Create rules. Account Get rule assembly now lives in `validators/account/impl/account.go`; Get normalizes the ID after its authorization/dependency checks and before the repository read. Search processes SearchRules after trusted principal preparation. Setup delegates password policy to the credential service; Roles has no request payload to validate. Create/Update normalization and validation remain split in `validators/account/helpers/requests.go`. Tests assert Create authorization, email/name and idempotency error precedence. |
| Identity Project Catalog | Existing Batch, Activation, Entitlement and Provision typed rules remain separate from trusted Owner/OwnerFor authorization. Added unit coverage for qualification/sorting, duplicates, activation, entitlement and provisioning in `internal/resources/tests/unit-test/validators/projectcatalog/`. |
| Foundation Person | Existing Get and Deactivate `ValidationRules` execute on canonical GIDs before repository reads. No completed rule or resource-root structure was reworked in this batch. |
| Integration Connection | Expanded `validators/connection` rules for OAuth begin/finish, test, watch, ListTests and action requests. Normalize and Validate callbacks are separate. Strategies process the rules after existing ownership/state checks and before provider or repository side effects. OAuth Finish preserves state consumption/provider matching precedence; action/test retain their existing byte-length and direction semantics. Create/Pair rules remain intact. |
| Operational DTO annotations | Retained the applicable `valid`, `notblank`, `uuidv7`, normalization and size annotations already present across Foundation, Identity, Audit and Registry operation DTOs. This batch did not add tags where annotation-first rejection would bypass the established domain error mapping, alter authorization/error precedence, or change UUID/byte-length semantics. The typed rule remains authoritative in those cases. |
| Infrastructure | `validators/messaging` assembles EventRules; `repository/messaging/impl/messaging.go:Enqueue` processes them before execution-scope binding and transactional persistence. Claim/lease, retry, mark-sent fencing and replay reads remain owned by Infrastructure. |
| Audit event consumer | `validators/events/impl/events.go` performs strict envelope decoding followed by typed normalization/validation. The activity consumer projects and validates before delivery metadata verification and persistence; invalid payloads and identity conflicts are recorded as rejected outcomes, while other failures retain retry behavior. |
| HTTP / client / worker boundaries | HTTP operation wrappers retain nested `validate:"valid"` DTO annotations where applicable. Public and typed-client calls enter the same service strategies; worker/event paths enter their consumer operation before projection/persistence. Existing route, workload authorization, strict decoding and resource-specific authorization checks remain ahead of input processing where required. |

## Confirmed scope decisions

- Account Roles is a no-input list operation; Setup password checks remain in the credential service where their transaction and error order are preserved.
- Authentication reset/change/setup password, proof, token and session rules are already enforced by their owning credential/proof/token operations. Duplicating them in Authentication would create competing validation policy.
- Integration Watch, ListTests and action checks run after existing connection ownership and state checks. OAuth Finish does not pre-empt provider/state matching with a new provider check.
- Project Catalog owner resolution remains trusted authorization and is not folded into input validation.
- Infrastructure enqueue validation remains before persistence inside the caller's transaction. Audit raw JSON decoding remains an explicit type-changing step before typed rules.
- No new shared validation abstraction, service policy in Launcher/Core, API contract, database schema, transaction boundary or mapper behavior was introduced.

## Verification

| Check | Result |
| --- | --- |
| `make backend-build` | Pass. Regenerated annotations and overlay, then built the Platform command. |
| `make backend-test` | Pass. Full Platform and Core test graph, including the new Authentication, Registration precedence, Project Catalog, Integration Connection and existing database/schema suites. |
| `make backend-lint` | Pass. Formatting, Platform import boundaries and Identity architecture consistency. |
| `bash backend/deployment/check-project-dependencies.sh` from `backend/projects/platform` | Pass: `grovehub: independent module and package graphs verified`. |
| Annotation target validation | Pass as part of `make backend-build` generation (`annotation/cmd check`). |
| `git diff --check` | Run after documentation and script edits; result recorded in final task verification. |

The dependency checker and annotation generator now share `.annotation-generation.lock`. The checker waits for a complete generated-source snapshot and passes an absolute overlay path to `go list`; this prevents transient missing generated files while the annotation generator replaces `.generated` trees.

No live production database was used. Existing database ownership and transactional behavior were preserved; repository/database tests ran as part of the full Platform test graph. There are no confirmed Validator-phase implementation gaps remaining. Mapper annotation cleanup remains outside this phase.
