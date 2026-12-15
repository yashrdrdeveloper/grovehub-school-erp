# Client and Accessor Refactoring Inventory

Reviewed baseline: `0c7ba53cd`  
Branch: `refactor-next`  
Status: **Phase 10 complete; Adapter phase not started**

## Final inventory

| Area | Final state | Evidence |
|---|---|---|
| Public Client resources | 18 resources across Foundation, Identity, Infrastructure, Integration, Audit and Registry | Resource roots expose contracts, approved aliases, constants, and direct implementation references |
| Client implementations | Internal | 12 generated implementation packages under `.generated/internal/app/client/**/impl`; other Client contracts are implemented by their owning internal services |
| Accessor packages | 10 under `internal/app/accessor` | Provider Client imports remain in consumer-owned Accessors or bootstrap composition |
| Generated Accessor forwarding | 4 methods across 3 Accessors | Identity→Foundation (2), Identity→Integration (1), Audit→Identity (1) |
| Typed `@RequestLine` methods | 28 | Generation and backend compilation passed |
| `@Proxy` methods | 13 | All are generated under internal implementations; none has a handwritten duplicate |
| Operator coverage | 374/374 statements | 100% |

## Service-by-service status

| Service | Completed Client and Accessor work |
|---|---|
| Foundation | Person Client and resource exports remain separated; Infrastructure event storage is consumed through Foundation's local capability boundary |
| Identity | Account Client is internal; Foundation forwarding is generated; Integration Accessor now exposes only `SendSystemMail`; Audit→Identity `Check` forwarding is generated; Registry and Infrastructure runtime capabilities remain constructor-injected. The unused same-service Invitation Client was removed and its redacted delivery projection moved to the Identity repository contract. |
| Infrastructure | Messaging Client implementation is generated internally. Public context and configuration helpers are direct function references to internal implementations. Broker, EventStore and subscription lifecycle contracts remain transport-neutral. |
| Integration | Connection and Mail implementations are generated internally; MailReconciliation uses its typed RequestLine contract; principal context operations are direct function references. Identity, Registry and Infrastructure capabilities remain behind local Accessors. |
| Audit | ProjectActivity and Receipt use typed RequestLine clients; Identity permission `Check` forwarding is generated; registration and verifier capabilities retain their local checks. |
| Registry | Project, Tenant, Capability, Workload and Authorization contracts expose only their approved Client surfaces. Duplicate implementation-local `RemoteConfig` was removed; the internal authorization contract owns the single definition. |

The remaining Accessor packages expose composition capabilities rather than ordinary provider method forwarding: Foundation/Audit/Identity/Integration event-store capabilities, subscription controls, Registry authorization and tenant state, and Integration's Identity verifier. They remain constructor-injected and internal.

## Proxy candidate resolution

| Owner | Methods | Resolution |
|---|---|---|
| Infrastructure Messaging | `Publish`, `PublishWithOptions`, `Consume`, `Health` | Generated in-process service forwarding. `Consume` accepts a callback and carries broker acknowledgement, readiness, cancellation and lifecycle semantics; these are not HTTP RequestLine operations. |
| Integration Connection | Provider listing/details, Create/Get/List/Disconnect, SendSystemMail, ExecuteAction | Generated in-process service forwarding. Identity's production dependency is narrowed to `SendSystemMail` through its Accessor; School's remote calls use its own authenticated HTTP Client. These local service APIs are not duplicate handwritten proxies. |
| Integration Mail | `Search` | Generated in-process operator capability. The trusted Identity reconciliation command uses Integration's runtime database role; remote reconciliation uses the separate workload-authenticated RequestLine Client. Converting this local operation to an HTTP request would change the trust and runtime path. |
| Identity Invitation | Delivery page query | Removed. Its only production caller was Identity's own reconciliation command, which now uses the Identity-owned repository projection. |

All 13 remaining `@Proxy` methods are generated in the owning service's internal Client implementation packages. The generated overlay and successful build verified those implementations. There are no parallel handwritten forwarding methods for them.

## Generator and architecture enforcement

- The Accessor generator validates the implementation receiver and dependency field, loads actual Go package types with the generated overlay, and checks that the target exists, is exported, accepts the forwarded context and assignable parameters, matches variadic declarations, and returns assignable results.
- The generator supports Accessors that combine annotated Client forwarding with separately implemented runtime capabilities. Only methods marked `@RequestConsumer` are generated.
- Fixture tests cover valid forwarding and compilation, mixed generated/manual capabilities, missing targets and dependencies, incompatible parameters/results, context requirements, variadic parity and result counts.
- Public Client packages are checked for function bodies; package-level function references remain permitted. Accessor declarations outside `internal/app/accessor` are rejected.
- The existing Platform architecture check rejects direct cross-service Client imports outside Accessors or explicit composition, foreign internal imports, and dependency/persistence boundary violations.
- Go compilation rejects import cycles; annotation generation rejects invalid declarations before compilation.
- Operator tests exercise Identity's Foundation client factory error and successful construction paths.

## Verification results

| Command | Result |
|---|---|
| `bash scripts/backend/generate-annotations.sh` | Passed; repeat generation produced deterministic output |
| Core Accessor generator fixture tests | Passed |
| `make backend-build` | Passed |
| `make backend-test` | Passed, including new Identity→Integration and Audit→Identity Accessor tests |
| `make backend-lint` | Passed, including Platform, Identity and 43-entity repository ownership checks |
| Core `GOWORK=off go vet ./...` | Passed |
| `python3 scripts/testing/platform-operator-coverage.py` | Passed, 374/374 (100%) |
| `make school-backend-build` / `make school-backend-test` | Passed |
| `make internal-backend-build` / `make internal-backend-test` | Passed |
| `git diff --check` | Passed |

The backend test target also ran the existing Infrastructure NATS/outbox and Integration mail delivery integration-test packages. They completed successfully in this environment.

## Remaining scope

No blocking Client, Accessor, Proxy or annotation-generation gap remains in Phase 10. The intentionally in-process Proxy contracts and runtime Accessor capabilities are listed above with their semantics. The standardized External Adapter refactoring is a separate next phase and was not started here.
