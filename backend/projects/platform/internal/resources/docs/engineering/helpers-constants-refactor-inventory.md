# Platform helpers and constants refactor inventory

Updated 2026-12-07 on `refactor-next`. This inventory records the implementation and checks performed against the current worktree. No history operations were performed.

## Ownership changes

- **Infrastructure:** moved broker environment keys, URL validation messages, schemes, and timeout defaults into the Infrastructure messaging config owner. Event/project/tenant/scope metadata keys now come from the public Infrastructure messaging contract. Outbox SQL fragments, column keys, lease/retry values, dispatcher batch/timeout/retention values, and dispatch log keys live with their repository or dispatch operation.
- **Registry:** named the token separator in the Registry credential owner. Capability registration limits, regex, namespace prefix, duplicate-key separator, and error messages now live with the capability implementation. Bootstrap administrator CLI flags, help text, diagnostics, timeout, and exit codes live with that command.
- **Audit:** split event validation constants into error, pattern, and limit groups. Added named pagination minima. Kept Identity permission-registration failures in the Audit Identity accessor and replay-source failure in the Audit replay command; the failures retain canonical error values.
- **Foundation:** named the two remaining bootstrap error messages at the Foundation bootstrap owner.
- **Integration:** named mail connection error text, delivery states and receipt page bounds, and MIME serialization values at the Integration owners. Identity consumes receipt contract values through the public Integration accessor/client contract.
- **Identity:** permission catalog display labels and mail reconciliation command values are named at Identity-owned scopes. Identity schema readiness no longer puts a function in a constants package; the ordered table list is assembled by the repository implementation.
- **Launcher:** named database/runtime configuration, HTTP/health/cache values, route labels, command values, server lifecycle timeouts, and serve/migration diagnostics within Launcher composition packages. No service policy or business classification was moved into Launcher.

## Audit method and retained literals

The read-only Go AST census parsed maintained non-test Go sources under all six services and Launcher, excluding resources and generated output. It counted 1,526 maintained Go files in the current tree and found no function declarations in paths named `constants`. The census also collected literal candidates; raw counts and duplicate spellings were not treated as findings because imports, annotations, struct tags, SQL syntax, test contracts, and independent domain values share spellings.

The implementation batches were based on ownership and caller review for the changed areas. Existing annotations, struct tags, generated sources, migration history, test fixture expectations, structural Go values, and domain values with separate owners remain literal or in their existing contract owner where required. Existing Core utilities were inspected and reused where their behavior matched; no shared-library restructuring or new generic helper was introduced.

## Verification

- `make backend-build` — passed after the final implementation batch; annotation generation and Platform executable compilation completed.
- `make backend-test` — passed after the final implementation batch, using the repository's annotation overlay.
- `make backend-lint` — passed; this also passed Platform and Identity architecture enforcement.
- `bash scripts/backend/check-platform-architecture.sh` and `bash scripts/backend/check-identity-architecture.sh` — passed via `make backend-lint`.
- Core and Platform `check-project-dependencies.sh` — passed. The directional allowlist permits Platform to import Core while preserving reverse and foreign-project restrictions.
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, and `make internal-backend-test` — passed.
- `git diff --check` — passed.
- The service-independence inventory records prior successful disposable-database migration, runtime-role/grant, and transactional outbox checks, plus the deferred Identity–Integration client wiring and cross-project lifecycle checks. This constants/helpers batch did not change those boundaries. A local PostgreSQL client was unavailable for rerunning the SQL role scripts in this pass.

## Scope note

This is an ownership-focused implementation inventory, not a claim that every string literal in all 1,526 files was manually adjudicated. The AST census is not a reliable automatic classifier for meaningful literals, so it does not justify a blanket literal gate. Any follow-up literal audit should use package/caller context and preserve the exceptions above; no coverage-only work was started.
