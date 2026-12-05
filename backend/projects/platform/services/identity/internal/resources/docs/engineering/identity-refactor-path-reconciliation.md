# Identity refactor path reconciliation

Baseline: `3756fee76859c72eca2dee676a870f4a3e5cf386`. Reviewed snapshot: `0e1f93a0d436787b1e9c31a08fdb02123824f8c2`. Both service trees were enumerated recursively without truncation; compare tracked blob SHA and paths, excluding generated overlays.

| Metric | Count |
|---|---:|
| Baseline files | 464 |
| Reviewed snapshot files | 786 |
| Same path, identical blob | 160 |
| Same path, changed blob | 261 |
| Baseline paths absent | 43 |
| Absent paths with identical blob at new path | 1 |
| New paths | 365 |

Every original path and every new path is accounted for below. A hash comparison is not source review, semantic equivalence, or test evidence. Absent paths without identical blobs may have been moved and edited, split, consolidated, or deleted; this report does not guess their replacements. The original roadmap and targeted review notes remain authoritative for reviewed behavior. The snapshot precedes this closure commit (which updates the RBAC fixture and documentation and adds this report).

## Baseline dispositions

| Original path | Snapshot disposition |
|---|---|
| `client/account/account.go` | Unchanged |
| `client/account/constants/error.go` | Modified |
| `client/auditpolicy/events.go` | Absent; replacement/deletion not established by hash |
| `client/auditpolicy/internal/dto/snapshot.go` | Absent; identical blob at `internal/app/events/auditpolicy/internal/dto/snapshot.go` |
| `client/auditpolicy/invitation.go` | Absent; replacement/deletion not established by hash |
| `client/auditpolicy/policy.go` | Absent; replacement/deletion not established by hash |
| `client/auditpolicy/snapshot.go` | Absent; replacement/deletion not established by hash |
| `client/authentication/authentication.go` | Unchanged |
| `client/invitation/invitation.go` | Unchanged |
| `client/invitation/reconciliation.go` | Unchanged |
| `client/projectcatalog/projectcatalog.go` | Modified |
| `internal/app/bootstrap/bootstrap.go` | Unchanged |
| `internal/app/bootstrap/constants/bootstrap.go` | Modified |
| `internal/app/bootstrap/constants/workers.go` | Modified |
| `internal/app/bootstrap/dependencies.go` | Modified |
| `internal/app/bootstrap/helpers/config.go` | Modified |
| `internal/app/bootstrap/impl/approval.go` | Absent; replacement/deletion not established by hash |
| `internal/app/bootstrap/impl/build.go` | Modified |
| `internal/app/bootstrap/impl/client.go` | Modified |
| `internal/app/bootstrap/impl/entrypoint.go` | Modified |
| `internal/app/bootstrap/impl/events.go` | Unchanged |
| `internal/app/bootstrap/impl/invitation.go` | Unchanged |
| `internal/app/bootstrap/impl/operator.go` | Modified |
| `internal/app/bootstrap/impl/reconciliation.go` | Modified |
| `internal/app/bootstrap/impl/repository.go` | Modified |
| `internal/app/bootstrap/impl/routes.go` | Modified |
| `internal/app/bootstrap/impl/runtime.go` | Modified |
| `internal/app/bootstrap/impl/services.go` | Modified |
| `internal/app/bootstrap/impl/workers.go` | Modified |
| `internal/app/client/account/impl/account.go` | Unchanged |
| `internal/app/client/invitation/impl/invitation.go` | Unchanged |
| `internal/app/config/config.go` | Modified |
| `internal/app/config/impl/config.go` | Modified |
| `internal/app/constants/approval/catalog.go` | Modified |
| `internal/app/constants/error/identity.go` | Unchanged |
| `internal/app/constants/feature/catalog.go` | Modified |
| `internal/app/constants/permission/administrator.go` | Unchanged |
| `internal/app/constants/permission/catalog.go` | Modified |
| `internal/app/constants/permission/delegation.go` | Modified |
| `internal/app/constants/permission/project.go` | Unchanged |
| `internal/app/constants/permission/registration.go` | Modified |
| `internal/app/constants/permission/set.go` | Unchanged |
| `internal/app/constants/persona/catalog.go` | Modified |
| `internal/app/constants/role/catalog.go` | Unchanged |
| `internal/app/controller/account/protected/account.go` | Unchanged |
| `internal/app/controller/account/protected/impl/account.go` | Modified |
| `internal/app/controller/accountrole/protected/accountrole.go` | Unchanged |
| `internal/app/controller/accountrole/protected/impl/accountrole.go` | Modified |
| `internal/app/controller/activation/public/activation.go` | Unchanged |
| `internal/app/controller/activation/public/impl/activation.go` | Modified |
| `internal/app/controller/approval/protected/approval.go` | Unchanged |
| `internal/app/controller/approval/protected/impl/approval.go` | Modified |
| `internal/app/controller/approval/protected/impl/mutations.go` | Modified |
| `internal/app/controller/authentication/protected/authentication.go` | Unchanged |
| `internal/app/controller/authentication/protected/impl/authentication.go` | Modified |
| `internal/app/controller/authentication/public/authentication.go` | Unchanged |
| `internal/app/controller/authentication/public/impl/authentication.go` | Modified |
| `internal/app/controller/capability/protected/capability.go` | Unchanged |
| `internal/app/controller/capability/protected/impl/capability.go` | Modified |
| `internal/app/controller/helpers/errors.go` | Modified |
| `internal/app/controller/projectcatalog/restricted/impl/lifecycle.go` | Modified |
| `internal/app/controller/projectcatalog/restricted/impl/projectcatalog.go` | Modified |
| `internal/app/controller/role/protected/impl/role.go` | Modified |
| `internal/app/controller/role/protected/role.go` | Unchanged |
| `internal/app/controller/session/restricted/impl/session.go` | Modified |
| `internal/app/controller/session/restricted/session.go` | Unchanged |
| `internal/app/dto/account/operations.go` | Modified |
| `internal/app/dto/account/params.go` | Unchanged |
| `internal/app/dto/account/request.go` | Modified |
| `internal/app/dto/account/response.go` | Modified |
| `internal/app/dto/account/roles.go` | Unchanged |
| `internal/app/dto/account/search_fields.go` | Absent; replacement/deletion not established by hash |
| `internal/app/dto/accountrole/assignment.go` | Modified |
| `internal/app/dto/accountrole/operations.go` | Modified |
| `internal/app/dto/accountrole/response.go` | Modified |
| `internal/app/dto/approval/authority.go` | Modified |
| `internal/app/dto/approval/operations.go` | Modified |
| `internal/app/dto/approval/read.go` | Modified |
| `internal/app/dto/approval/request.go` | Modified |
| `internal/app/dto/authentication/operations.go` | Modified |
| `internal/app/dto/authentication/request.go` | Unchanged |
| `internal/app/dto/authentication/response.go` | Modified |
| `internal/app/dto/capability/response.go` | Modified |
| `internal/app/dto/invitation/delivery.go` | Modified |
| `internal/app/dto/registration/request.go` | Unchanged |
| `internal/app/dto/registration/response.go` | Modified |
| `internal/app/dto/role/operations.go` | Modified |
| `internal/app/dto/role/permissions.go` | Unchanged |
| `internal/app/dto/role/request.go` | Unchanged |
| `internal/app/dto/role/response.go` | Unchanged |
| `internal/app/dto/role/search_fields.go` | Absent; replacement/deletion not established by hash |
| `internal/app/entity/account.go` | Modified |
| `internal/app/entity/approval_request.go` | Modified |
| `internal/app/entity/credential.go` | Unchanged |
| `internal/app/entity/invitation.go` | Modified |
| `internal/app/entity/password_token.go` | Modified |
| `internal/app/entity/role.go` | Modified |
| `internal/app/entity/session.go` | Unchanged |
| `internal/app/events/helpers/scope.go` | Unchanged |
| `internal/app/events/producers/account/account.go` | Modified |
| `internal/app/events/producers/account/impl/account.go` | Modified |
| `internal/app/events/producers/account/operations/changed/changed.go` | Modified |
| `internal/app/events/producers/accountmetadata/accountmetadata.go` | Unchanged |
| `internal/app/events/producers/accountmetadata/impl/accountmetadata.go` | Modified |
| `internal/app/events/producers/accountmetadata/operations/changed/changed.go` | Modified |
| `internal/app/events/producers/approval/approval.go` | Modified |
| `internal/app/events/producers/approval/impl/approval.go` | Modified |
| `internal/app/events/producers/approval/operations/changed/changed.go` | Modified |
| `internal/app/events/producers/invitation/invitation.go` | Modified |
| `internal/app/events/producers/registration/impl/registration.go` | Modified |
| `internal/app/events/producers/registration/registration.go` | Unchanged |
| `internal/app/events/producers/resource/impl/resource.go` | Modified |
| `internal/app/events/producers/resource/operations/changed/changed.go` | Modified |
| `internal/app/events/producers/resource/resource.go` | Unchanged |
| `internal/app/events/producers/rolemetadata/impl/rolemetadata.go` | Modified |
| `internal/app/events/producers/rolemetadata/operations/changed/changed.go` | Modified |
| `internal/app/events/producers/rolemetadata/rolemetadata.go` | Unchanged |
| `internal/app/mappers/account/account.go` | Modified |
| `internal/app/mappers/account/impl/account.go` | Modified |
| `internal/app/mappers/role/role.go` | Modified |
| `internal/app/repository/account/account.go` | Unchanged |
| `internal/app/repository/account/constants/account.query.go` | Modified |
| `internal/app/repository/account/constants/metadata.query.go` | Unchanged |
| `internal/app/repository/account/constants/registration.query.go` | Unchanged |
| `internal/app/repository/account/constants/status.query.go` | Unchanged |
| `internal/app/repository/account/helpers/search/config.go` | Modified |
| `internal/app/repository/account/impl/account.go` | Modified |
| `internal/app/repository/account/impl/metadata.go` | Modified |
| `internal/app/repository/account/impl/registration.go` | Modified |
| `internal/app/repository/account/impl/setup.go` | Modified |
| `internal/app/repository/account/impl/status.go` | Modified |
| `internal/app/repository/account/metadata.go` | Modified |
| `internal/app/repository/account/registration.go` | Modified |
| `internal/app/repository/account/setup.go` | Unchanged |
| `internal/app/repository/account/status.go` | Modified |
| `internal/app/repository/accountrole/accountrole.go` | Modified |
| `internal/app/repository/accountrole/constants/accountrole.query.go` | Unchanged |
| `internal/app/repository/accountrole/constants/replacement.query.go` | Modified |
| `internal/app/repository/accountrole/helpers/replacement.go` | Unchanged |
| `internal/app/repository/accountrole/impl/accountrole.go` | Modified |
| `internal/app/repository/accountrole/impl/replacement.go` | Modified |
| `internal/app/repository/accountrole/replacement.go` | Modified |
| `internal/app/repository/approval/approval.go` | Modified |
| `internal/app/repository/approval/constants/approval.query.go` | Unchanged |
| `internal/app/repository/approval/constants/read.query.go` | Modified |
| `internal/app/repository/approval/helpers/search/config.go` | Modified |
| `internal/app/repository/approval/impl/approval.go` | Modified |
| `internal/app/repository/approval/impl/read.go` | Modified |
| `internal/app/repository/approval/read.go` | Unchanged |
| `internal/app/repository/approvalpolicy/constants/policy.query.go` | Unchanged |
| `internal/app/repository/approvalpolicy/constants/readiness.query.go` | Unchanged |
| `internal/app/repository/approvalpolicy/helpers/manifest.go` | Modified |
| `internal/app/repository/approvalpolicy/impl/policy.go` | Modified |
| `internal/app/repository/approvalpolicy/impl/readiness.go` | Modified |
| `internal/app/repository/approvalpolicy/policy.go` | Modified |
| `internal/app/repository/authority/authority.go` | Unchanged |
| `internal/app/repository/authority/constants/administrator.query.go` | Unchanged |
| `internal/app/repository/authority/constants/global.query.go` | Modified |
| `internal/app/repository/authority/guard.go` | Unchanged |
| `internal/app/repository/authority/impl/administrator.go` | Modified |
| `internal/app/repository/authority/impl/authority.go` | Modified |
| `internal/app/repository/authority/impl/global.go` | Modified |
| `internal/app/repository/authorization/authorization.go` | Modified |
| `internal/app/repository/authorization/helpers/snapshot.go` | Modified |
| `internal/app/repository/authorization/impl/authorization.go` | Modified |
| `internal/app/repository/authorization/snapshot.go` | Modified |
| `internal/app/repository/capability/catalog.go` | Modified |
| `internal/app/repository/capability/constants/catalog.query.go` | Unchanged |
| `internal/app/repository/capability/impl/catalog.go` | Modified |
| `internal/app/repository/credential/credential.go` | Modified |
| `internal/app/repository/credential/impl/credential.go` | Modified |
| `internal/app/repository/invitation/cooldown.go` | Unchanged |
| `internal/app/repository/invitation/impl/audit.go` | Modified |
| `internal/app/repository/invitation/impl/cooldown.go` | Modified |
| `internal/app/repository/invitation/impl/delivery.go` | Modified |
| `internal/app/repository/invitation/impl/invitation.go` | Modified |
| `internal/app/repository/invitation/invitation.go` | Unchanged |
| `internal/app/repository/ownership/ownership.go` | Modified |
| `internal/app/repository/passwordtoken/impl/token.go` | Modified |
| `internal/app/repository/passwordtoken/token.go` | Unchanged |
| `internal/app/repository/projectcatalog/constants/lifecycle.go` | Unchanged |
| `internal/app/repository/projectcatalog/constants/provision.go` | Unchanged |
| `internal/app/repository/projectcatalog/constants/query.go` | Unchanged |
| `internal/app/repository/projectcatalog/impl/lifecycle.go` | Modified |
| `internal/app/repository/projectcatalog/impl/projectcatalog.go` | Modified |
| `internal/app/repository/projectcatalog/impl/provision.go` | Modified |
| `internal/app/repository/projectcatalog/projectcatalog.go` | Unchanged |
| `internal/app/repository/rbacprovision/constants/query.go` | Unchanged |
| `internal/app/repository/rbacprovision/impl/provision.go` | Modified |
| `internal/app/repository/rbacprovision/impl/readiness.go` | Modified |
| `internal/app/repository/rbacprovision/provision.go` | Modified |
| `internal/app/repository/rbacprovision/readiness.go` | Unchanged |
| `internal/app/repository/registry/constants/registry.query.go` | Unchanged |
| `internal/app/repository/registry/helpers/registry.go` | Modified |
| `internal/app/repository/registry/impl/registry.go` | Unchanged |
| `internal/app/repository/registry/registry.go` | Unchanged |
| `internal/app/repository/role/catalog.go` | Unchanged |
| `internal/app/repository/role/constants/lifecycle.query.go` | Unchanged |
| `internal/app/repository/role/constants/permissions.query.go` | Unchanged |
| `internal/app/repository/role/constants/role.query.go` | Modified |
| `internal/app/repository/role/draft_permissions.go` | Modified |
| `internal/app/repository/role/helpers/draft.go` | Unchanged |
| `internal/app/repository/role/helpers/lifecycle.go` | Unchanged |
| `internal/app/repository/role/helpers/permissions.go` | Modified |
| `internal/app/repository/role/helpers/search/config.go` | Modified |
| `internal/app/repository/role/impl/catalog.go` | Modified |
| `internal/app/repository/role/impl/draft_permissions.go` | Modified |
| `internal/app/repository/role/impl/lifecycle.go` | Modified |
| `internal/app/repository/role/impl/metadata.go` | Modified |
| `internal/app/repository/role/impl/permissions.go` | Modified |
| `internal/app/repository/role/impl/role.go` | Modified |
| `internal/app/repository/role/impl/search.go` | Modified |
| `internal/app/repository/role/impl/update.go` | Modified |
| `internal/app/repository/role/lifecycle.go` | Unchanged |
| `internal/app/repository/role/metadata.go` | Unchanged |
| `internal/app/repository/role/role.go` | Modified |
| `internal/app/repository/session/impl/session.go` | Modified |
| `internal/app/repository/session/impl/tenant.go` | Modified |
| `internal/app/repository/session/session.go` | Modified |
| `internal/app/routes/http.go` | Modified |
| `internal/app/services/account/account.go` | Modified |
| `internal/app/services/account/helpers/lifecycle.go` | Modified |
| `internal/app/services/account/helpers/roles.go` | Unchanged |
| `internal/app/services/account/helpers/search_details.go` | Unchanged |
| `internal/app/services/account/impl/account.go` | Modified |
| `internal/app/services/account/impl/guarded.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/account/impl/onboarding.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/account/operations/get/get.go` | Unchanged |
| `internal/app/services/account/operations/get/impl/get.go` | Modified |
| `internal/app/services/account/operations/personprofile/profile.go` | Modified |
| `internal/app/services/account/operations/roles/roles.go` | Modified |
| `internal/app/services/account/operations/search/flows/search.go` | Unchanged |
| `internal/app/services/account/operations/search/search.go` | Modified |
| `internal/app/services/account/operations/search/strategies/impl/search.go` | Modified |
| `internal/app/services/account/operations/search/strategies/strategy.go` | Unchanged |
| `internal/app/services/account/operations/setup/eligibility/eligibility.go` | Modified |
| `internal/app/services/account/operations/setup/eligibility/proof.go` | Modified |
| `internal/app/services/account/operations/setup/impl/normalized.go` | Modified |
| `internal/app/services/account/operations/setup/setup.go` | Unchanged |
| `internal/app/services/account/operations/transition/normalized.go` | Modified |
| `internal/app/services/account/operations/update/impl/normalized.go` | Modified |
| `internal/app/services/account/operations/update/update.go` | Unchanged |
| `internal/app/services/accountrole/accountrole.go` | Unchanged |
| `internal/app/services/accountrole/impl/accountrole.go` | Modified |
| `internal/app/services/accountrole/operations/preview/preview.go` | Modified |
| `internal/app/services/accountrole/operations/replace/replace.go` | Modified |
| `internal/app/services/approval/approval.go` | Unchanged |
| `internal/app/services/approval/helpers/authority.go` | Modified |
| `internal/app/services/approval/helpers/integrity.go` | Modified |
| `internal/app/services/approval/helpers/lifecycle.go` | Modified |
| `internal/app/services/approval/helpers/read.go` | Modified |
| `internal/app/services/approval/helpers/resource.go` | Unchanged |
| `internal/app/services/approval/helpers/reviewer.go` | Modified |
| `internal/app/services/approval/helpers/state.go` | Unchanged |
| `internal/app/services/approval/helpers/visibility.go` | Modified |
| `internal/app/services/approval/impl/approval.go` | Modified |
| `internal/app/services/approval/impl/authority.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/cancel.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/decision.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/effect.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/executor.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/read.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/resource.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/impl/target.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/approval/operations/cutover/gate.go` | Modified |
| `internal/app/services/approval/operations/state/state.go` | Modified |
| `internal/app/services/approval/read.go` | Unchanged |
| `internal/app/services/authentication/authentication.go` | Modified |
| `internal/app/services/authentication/errors.go` | Modified |
| `internal/app/services/authentication/helpers/project.go` | Unchanged |
| `internal/app/services/authentication/helpers/secrets.go` | Modified |
| `internal/app/services/authentication/impl/activity.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/authentication/impl/authentication.go` | Modified |
| `internal/app/services/authentication/impl/onboarding.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/authentication/impl/recovery.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/authentication/operations/changepassword/changepassword.go` | Unchanged |
| `internal/app/services/authentication/operations/changepassword/impl/changepassword.go` | Modified |
| `internal/app/services/authentication/operations/exchange/exchange.go` | Unchanged |
| `internal/app/services/authentication/operations/exchange/impl/exchange.go` | Modified |
| `internal/app/services/authentication/operations/forgot/forgot.go` | Unchanged |
| `internal/app/services/authentication/operations/forgot/impl/forgot.go` | Modified |
| `internal/app/services/authentication/operations/logout/impl/logout.go` | Modified |
| `internal/app/services/authentication/operations/logout/logout.go` | Unchanged |
| `internal/app/services/authentication/operations/logoutall/impl/logoutall.go` | Modified |
| `internal/app/services/authentication/operations/logoutall/logoutall.go` | Unchanged |
| `internal/app/services/authentication/operations/me/impl/me.go` | Modified |
| `internal/app/services/authentication/operations/me/me.go` | Unchanged |
| `internal/app/services/authentication/operations/reauthenticate/impl/reauthenticate.go` | Modified |
| `internal/app/services/authentication/operations/reauthenticate/reauthenticate.go` | Unchanged |
| `internal/app/services/authentication/operations/reconciletenant/worker.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/authentication/operations/refresh/refresh.go` | Modified |
| `internal/app/services/authentication/operations/resetpassword/impl/resetpassword.go` | Modified |
| `internal/app/services/authentication/operations/resetpassword/resetpassword.go` | Unchanged |
| `internal/app/services/authentication/operations/revokesession/impl/revokesession.go` | Modified |
| `internal/app/services/authentication/operations/revokesession/revokesession.go` | Unchanged |
| `internal/app/services/authentication/operations/sessions/impl/sessions.go` | Modified |
| `internal/app/services/authentication/operations/sessions/sessions.go` | Unchanged |
| `internal/app/services/authentication/strategies/normal/normal.go` | Modified |
| `internal/app/services/authentication/strategies/normal/operations/login/login.go` | Modified |
| `internal/app/services/authentication/strategies/oidc/strategy.go` | Modified |
| `internal/app/services/authentication/strategies/strategy.go` | Unchanged |
| `internal/app/services/authorization/authorization.go` | Modified |
| `internal/app/services/authorization/impl/authorization.go` | Modified |
| `internal/app/services/authorization/operations/delegation/delegation.go` | Modified |
| `internal/app/services/authorization/operations/evaluate/evaluate.go` | Modified |
| `internal/app/services/authorization/operations/protect/protect.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/bootstrapadmin/operations/provision/admin.go` | Modified |
| `internal/app/services/capability/capability.go` | Unchanged |
| `internal/app/services/capability/helpers/discovery.go` | Modified |
| `internal/app/services/capability/impl/capability.go` | Modified |
| `internal/app/services/credential/credential.go` | Modified |
| `internal/app/services/credential/helpers/password.go` | Modified |
| `internal/app/services/credential/impl/credential.go` | Modified |
| `internal/app/services/projectcatalog/operations/prepare/lifecycle.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/projectcatalog/operations/prepare/prepare.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/projectcatalog/operations/prepare/provision.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/rbacprovision/operations/cli/cli.go` | Modified |
| `internal/app/services/rbacprovision/operations/cli/helpers/input.go` | Unchanged |
| `internal/app/services/registration/operations/invitation/approved.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/registration/operations/invitation/invitation.go` | Modified |
| `internal/app/services/registration/operations/invitation/tenant.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/registration/operations/invitation/worker.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/registration/operations/register/flows/register.go` | Modified |
| `internal/app/services/registration/operations/register/helpers/mail.go` | Modified |
| `internal/app/services/registration/operations/register/helpers/normalized.go` | Modified |
| `internal/app/services/registration/operations/register/normalized.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/registration/operations/register/person.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/registration/operations/register/register.go` | Unchanged |
| `internal/app/services/registration/operations/resend/impl/normalized.go` | Modified |
| `internal/app/services/registration/operations/resend/resend.go` | Modified |
| `internal/app/services/registration/registration.go` | Unchanged |
| `internal/app/services/registry/helpers/registry.batch.go` | Unchanged |
| `internal/app/services/registry/impl/registry.go` | Modified |
| `internal/app/services/registry/registry.go` | Unchanged |
| `internal/app/services/role/impl/audited.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/role/impl/permissions.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/role/impl/role.go` | Modified |
| `internal/app/services/role/impl/search.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/role/operations/lifecycle/lifecycle.go` | Modified |
| `internal/app/services/role/operations/search/search.go` | Absent; replacement/deletion not established by hash |
| `internal/app/services/role/role.go` | Modified |
| `internal/app/services/security/execution/account.go` | Modified |
| `internal/app/services/security/impl/access.go` | Modified |
| `internal/app/services/security/operations/routepolicy/policy.go` | Modified |
| `internal/app/services/security/principal/principal.go` | Modified |
| `internal/app/services/security/security.go` | Modified |
| `internal/app/strategies/command/bootstrapadmin/bootstrapadmin.go` | Unchanged |
| `internal/app/strategies/command/mailreconcile/mailreconcile.go` | Unchanged |
| `internal/app/strategies/command/rbacprovision/rbacprovision.go` | Unchanged |
| `internal/app/transport/cookies/constants.go` | Modified |
| `internal/app/transport/cookies/cookies.go` | Unchanged |
| `internal/app/transport/cookies/impl/cookies.go` | Modified |
| `internal/app/validators/account/account.go` | Unchanged |
| `internal/app/validators/account/helpers/roles.go` | Modified |
| `internal/app/validators/account/helpers/search.go` | Modified |
| `internal/app/validators/account/impl/account.go` | Modified |
| `internal/app/validators/accountrole/accountrole.go` | Modified |
| `internal/app/validators/approval/search.go` | Modified |
| `internal/app/validators/role/helpers/search.go` | Modified |
| `internal/app/validators/role/role.go` | Modified |
| `internal/app/validators/role/search.go` | Modified |
| `internal/resources/api/openapi/v1/openapi.yaml` | Unchanged |
| `internal/resources/docs/README.md` | Unchanged |
| `internal/resources/docs/engineering/README.md` | Modified |
| `internal/resources/docs/engineering/architecture.md` | Modified |
| `internal/resources/docs/engineering/first_admin_bootstrap.md` | Unchanged |
| `internal/resources/docs/product/README.md` | Unchanged |
| `internal/resources/docs/product/api_workflows.md` | Unchanged |
| `internal/resources/migrations/000001_create_identity_schema.sql` | Modified |
| `internal/resources/migrations/202611180001_password_setup.sql` | Unchanged |
| `internal/resources/migrations/202611180002_sessions.sql` | Unchanged |
| `internal/resources/migrations/202611180003_identity_rebuild.sql` | Unchanged |
| `internal/resources/migrations/202611180004_rename_invitations.sql` | Unchanged |
| `internal/resources/migrations/202611200001_setup_attempts.sql` | Unchanged |
| `internal/resources/migrations/202611260001_rbac_schema.sql` | Unchanged |
| `internal/resources/migrations/202611260002_tenant_rbac_provision_receipts.sql` | Unchanged |
| `internal/resources/migrations/202611260003_tenant_approval_schema.sql` | Unchanged |
| `internal/resources/migrations/202611260004_approval_audit.sql` | Unchanged |
| `internal/resources/migrations/202611260005_resource_audit.sql` | Unchanged |
| `internal/resources/migrations/202611260006_approval_policy_receipts.sql` | Unchanged |
| `internal/resources/migrations/202611260007_role_metadata_audit.sql` | Unchanged |
| `internal/resources/migrations/202611260008_registration_receipts.sql` | Unchanged |
| `internal/resources/migrations/202611260009_setup_token_version.sql` | Unchanged |
| `internal/resources/migrations/202611260010_account_metadata_audit.sql` | Unchanged |
| `internal/resources/migrations/202611260011_invitation_suppression.sql` | Unchanged |
| `internal/resources/migrations/202611260012_invitation_delivery_audit.sql` | Unchanged |
| `internal/resources/migrations/202611260013_invitation_uncertainty.sql` | Unchanged |
| `internal/resources/migrations/202611260014_recovery_token_version.sql` | Unchanged |
| `internal/resources/migrations/202611260015_retire_identity_audit.sql` | Modified |
| `internal/resources/migrations/202611260016_retire_invitation_delivery_audit.sql` | Modified |
| `internal/resources/migrations/202611280001_session_generation.sql` | Unchanged |
| `internal/resources/migrations/202611280002_password_token_generation.sql` | Unchanged |
| `internal/resources/migrations/202611280003_lifecycle_query_indexes.sql` | Unchanged |
| `internal/resources/migrations/202611300001_project_capability_ownership.sql` | Unchanged |
| `internal/resources/migrations/202611300002_project_permission_provision_receipts.sql` | Unchanged |
| `internal/resources/migrations/migrate.go` | Modified |
| `internal/resources/resources.go` | Modified |
| `internal/resources/templates/registration/password_setup.html` | Unchanged |
| `internal/resources/tests/helpers/operatorfixture/fixture.go` | Unchanged |
| `internal/resources/tests/integration-test/lifecycle/lifecycle_test.go` | Modified |
| `internal/resources/tests/integration-test/rbac/account_lifecycle.go` | Modified |
| `internal/resources/tests/integration-test/rbac/account_metadata.go` | Modified |
| `internal/resources/tests/integration-test/rbac/administrator.go` | Modified |
| `internal/resources/tests/integration-test/rbac/approval.go` | Unchanged |
| `internal/resources/tests/integration-test/rbac/approval_policy.go` | Modified |
| `internal/resources/tests/integration-test/rbac/approval_workflow_test.go` | Modified |
| `internal/resources/tests/integration-test/rbac/approved_setup.go` | Modified |
| `internal/resources/tests/integration-test/rbac/capability.go` | Modified |
| `internal/resources/tests/integration-test/rbac/execution.go` | Modified |
| `internal/resources/tests/integration-test/rbac/rbac_test.go` | Modified |
| `internal/resources/tests/integration-test/rbac/recovery.go` | Modified |
| `internal/resources/tests/integration-test/rbac/registration.go` | Modified |
| `internal/resources/tests/integration-test/rbac/role_metadata.go` | Modified |
| `internal/resources/tests/integration-test/rbac/tenant_sessions.go` | Modified |
| `internal/resources/tests/mocks/operatordatabase/database.go` | Unchanged |
| `internal/resources/tests/unit-test/authentication/secrets_test.go` | Unchanged |
| `internal/resources/tests/unit-test/client/account/impl/account_test.go` | Unchanged |
| `internal/resources/tests/unit-test/client/invitation/impl/invitation_test.go` | Unchanged |
| `internal/resources/tests/unit-test/client/invitation/reconciliation_test.go` | Modified |
| `internal/resources/tests/unit-test/config/config_test.go` | Unchanged |
| `internal/resources/tests/unit-test/controller/session/restricted/impl/session_test.go` | Unchanged |
| `internal/resources/tests/unit-test/credential/password_test.go` | Unchanged |
| `internal/resources/tests/unit-test/events/helpers/scope_test.go` | Unchanged |
| `internal/resources/tests/unit-test/events/producers/account/impl/account_test.go` | Modified |
| `internal/resources/tests/unit-test/mappers/account/impl/account_test.go` | Modified |
| `internal/resources/tests/unit-test/registration/mail_test.go` | Modified |
| `internal/resources/tests/unit-test/repository/accountrole/helpers/replacement_test.go` | Unchanged |
| `internal/resources/tests/unit-test/repository/approvalpolicy/helpers/manifest_test.go` | Modified |
| `internal/resources/tests/unit-test/repository/authorization/authorization_test.go` | Unchanged |
| `internal/resources/tests/unit-test/repository/authorization/suite_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/account/impl/onboarding_test.go` | Modified |
| `internal/resources/tests/unit-test/services/account/operations/personprofile/profile_test.go` | Modified |
| `internal/resources/tests/unit-test/services/accountrole/operations/preview/preview_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/services/approval/helpers/authority_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/approval/helpers/lifecycle_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/approval/operations/cutover/gate_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/services/approval/operations/state/state_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/authentication/helpers/project_test.go` | Modified |
| `internal/resources/tests/unit-test/services/authentication/operations/reconciletenant/worker_test.go` | Modified |
| `internal/resources/tests/unit-test/services/authorization/authorization_test.go` | Modified |
| `internal/resources/tests/unit-test/services/authorization/operations/delegation/delegation_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/authorization/operations/evaluate/evaluate_test.go` | Modified |
| `internal/resources/tests/unit-test/services/authorization/operations/protect/protect_test.go` | Modified |
| `internal/resources/tests/unit-test/services/capability/helpers/discovery_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/rbacmigration/operations/cli/helpers/input_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/services/rbacmigration/operations/manifest/manifest_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/services/rbacmigration/operations/plan/plan_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/services/registration/operations/invitation/tenant_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/services/registry/registry_test.go` | Unchanged |
| `internal/resources/tests/unit-test/services/role/operations/lifecycle/lifecycle_test.go` | Modified |
| `internal/resources/tests/unit-test/services/role/role_test.go` | Modified |
| `internal/resources/tests/unit-test/services/security/execution/project_test.go` | Modified |
| `internal/resources/tests/unit-test/services/security/operations/routepolicy/policy_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/strategies/command/bootstrapadmin/bootstrapadmin_test.go` | Unchanged |
| `internal/resources/tests/unit-test/strategies/command/mailreconcile/mailreconcile_test.go` | Modified |
| `internal/resources/tests/unit-test/strategies/command/rbacmigrate/rbacmigrate_test.go` | Absent; replacement/deletion not established by hash |
| `internal/resources/tests/unit-test/validators/account_test.go` | Modified |
| `internal/resources/tests/unit-test/validators/accountrole/accountrole_test.go` | Unchanged |
| `internal/resources/tests/unit-test/validators/principal_tenant_test.go` | Unchanged |
| `internal/resources/tests/unit-test/validators/role/role_test.go` | Unchanged |
| `internal/resources/tests/unit-test/validators/role/search_test.go` | Modified |
| `internal/resources/tests/unit-test/validators/roles_authorization_test.go` | Modified |
| `internal/resources/tests/unit-test/validators/roles_test.go` | Modified |
| `main.go` | Unchanged |

## Added paths

- `internal/app/bootstrap/account/account.go`
- `internal/app/bootstrap/accountrole/accountrole.go`
- `internal/app/bootstrap/approval/approval.go`
- `internal/app/bootstrap/approval/executor.go`
- `internal/app/bootstrap/approval/read.go`
- `internal/app/bootstrap/authentication/authentication.go`
- `internal/app/bootstrap/authorization/authorization.go`
- `internal/app/bootstrap/capability/capability.go`
- `internal/app/bootstrap/constants/dependencies.go`
- `internal/app/bootstrap/helpers/dependencies.go`
- `internal/app/bootstrap/impl/projectcatalog.go`
- `internal/app/bootstrap/registration/registration.go`
- `internal/app/bootstrap/registry/registry.go`
- `internal/app/bootstrap/role/role.go`
- `internal/app/bootstrap/workers/workers.go`
- `internal/app/config/constants/environment.go`
- `internal/app/config/constants/errors.go`
- `internal/app/config/helpers/credentials.go`
- `internal/app/config/helpers/urls.go`
- `internal/app/constants/authentication/reconciliation.go`
- `internal/app/constants/authentication/session.go`
- `internal/app/constants/capability/actions.go`
- `internal/app/constants/events/events.go`
- `internal/app/constants/events/invitation.go`
- `internal/app/constants/events/metadata.go`
- `internal/app/constants/invitation/copy.go`
- `internal/app/constants/invitation/delivery.go`
- `internal/app/constants/lifecycle/actions.go`
- `internal/app/constants/searchfield/fields.go`
- `internal/app/controller/account/protected/contracts.go`
- `internal/app/controller/account/protected/impl/create.go`
- `internal/app/controller/account/protected/impl/get.go`
- `internal/app/controller/account/protected/impl/personprofile.go`
- `internal/app/controller/account/protected/impl/resend.go`
- `internal/app/controller/account/protected/impl/roles.go`
- `internal/app/controller/account/protected/impl/search.go`
- `internal/app/controller/account/protected/impl/transition.go`
- `internal/app/controller/account/protected/impl/update.go`
- `internal/app/controller/account/restricted/account.go`
- `internal/app/controller/accountrole/protected/impl/get.go`
- `internal/app/controller/accountrole/protected/impl/preview.go`
- `internal/app/controller/activation/public/impl/setup.go`
- `internal/app/controller/activation/public/impl/setupstatus.go`
- `internal/app/controller/approval/protected/impl/approve.go`
- `internal/app/controller/approval/protected/impl/cancel.go`
- `internal/app/controller/approval/protected/impl/detail.go`
- `internal/app/controller/approval/protected/impl/execute.go`
- `internal/app/controller/approval/protected/impl/history.go`
- `internal/app/controller/approval/protected/impl/inbox.go`
- `internal/app/controller/approval/protected/impl/pendingcount.go`
- `internal/app/controller/approval/protected/impl/reject.go`
- `internal/app/controller/approval/protected/impl/submitassignment.go`
- `internal/app/controller/approval/protected/impl/submitpermissions.go`
- `internal/app/controller/authentication/protected/impl/changepassword.go`
- `internal/app/controller/authentication/protected/impl/logout.go`
- `internal/app/controller/authentication/protected/impl/logoutall.go`
- `internal/app/controller/authentication/protected/impl/me.go`
- `internal/app/controller/authentication/protected/impl/reauthenticate.go`
- `internal/app/controller/authentication/protected/impl/revokesession.go`
- `internal/app/controller/authentication/protected/impl/sessions.go`
- `internal/app/controller/authentication/public/impl/exchange.go`
- `internal/app/controller/authentication/public/impl/forgotpassword.go`
- `internal/app/controller/authentication/public/impl/login.go`
- `internal/app/controller/authentication/public/impl/proof.go`
- `internal/app/controller/authentication/public/impl/refresh.go`
- `internal/app/controller/authentication/public/impl/resetgrantstatus.go`
- `internal/app/controller/authentication/public/impl/resetpassword.go`
- `internal/app/controller/capability/protected/impl/catalog.go`
- `internal/app/controller/capability/protected/impl/discover.go`
- `internal/app/controller/constants/http.go`
- `internal/app/controller/constants/response.go`
- `internal/app/controller/helpers/pipeline.go`
- `internal/app/controller/projectcatalog/restricted/helpers/request.go`
- `internal/app/controller/projectcatalog/restricted/helpers/response.go`
- `internal/app/controller/projectcatalog/restricted/impl/handler.go`
- `internal/app/controller/projectcatalog/restricted/impl/provision.go`
- `internal/app/controller/projectcatalog/restricted/projectcatalog.go`
- `internal/app/controller/role/protected/impl/createdraft.go`
- `internal/app/controller/role/protected/impl/get.go`
- `internal/app/controller/role/protected/impl/permissions.go`
- `internal/app/controller/role/protected/impl/previewpermissions.go`
- `internal/app/controller/role/protected/impl/search.go`
- `internal/app/controller/role/protected/impl/updatemetadata.go`
- `internal/app/controller/session/restricted/helpers/execution.go`
- `internal/app/controller/session/restricted/helpers/proof.go`
- `internal/app/dto/account/invitation.go`
- `internal/app/dto/invitation/content.go`
- `internal/app/entity/account_status.go`
- `internal/app/entity/role_status.go`
- `internal/app/entity/token_purpose.go`
- `internal/app/events/auditpolicy/events.go`
- `internal/app/events/auditpolicy/helpers/invitation.go`
- `internal/app/events/auditpolicy/internal/dto/details.go`
- `internal/app/events/auditpolicy/internal/dto/snapshot.go`
- `internal/app/events/auditpolicy/invitation.go`
- `internal/app/events/auditpolicy/policy.go`
- `internal/app/events/auditpolicy/snapshot.go`
- `internal/app/events/producers/account/helpers/validation.go`
- `internal/app/events/producers/accountmetadata/helpers/validation.go`
- `internal/app/events/producers/authentication/authentication.go`
- `internal/app/events/producers/authentication/impl/authentication.go`
- `internal/app/events/producers/registration/operations/changed/changed.go`
- `internal/app/events/producers/resource/helpers/contract.go`
- `internal/app/events/producers/rolemetadata/helpers/validation.go`
- `internal/app/mappers/account/helpers/roles.go`
- `internal/app/mappers/accountrole/accountrole.go`
- `internal/app/mappers/accountrole/impl/accountrole.go`
- `internal/app/mappers/approval/approval.go`
- `internal/app/mappers/approval/impl/approval.go`
- `internal/app/mappers/approval/impl/detail.go`
- `internal/app/mappers/role/helpers/personas.go`
- `internal/app/mappers/role/impl/role.go`
- `internal/app/repository/account/constants/errors.go`
- `internal/app/repository/account/impl/errors.go`
- `internal/app/repository/account/impl/ownership.go`
- `internal/app/repository/account/impl/read.go`
- `internal/app/repository/account/impl/search.go`
- `internal/app/repository/account/impl/write.go`
- `internal/app/repository/accountrole/impl/assignments.go`
- `internal/app/repository/approval/impl/create.go`
- `internal/app/repository/approval/impl/decision.go`
- `internal/app/repository/approval/impl/get.go`
- `internal/app/repository/approval/impl/lookup.go`
- `internal/app/repository/approval/impl/policy.go`
- `internal/app/repository/approval/impl/search.go`
- `internal/app/repository/approvalpolicy/helpers/reviewers.go`
- `internal/app/repository/approvalpolicy/impl/activate.go`
- `internal/app/repository/approvalpolicy/impl/revision.go`
- `internal/app/repository/authorization/constants/snapshot.query.go`
- `internal/app/repository/credential/constants/credential.query.go`
- `internal/app/repository/invitation/constants/invitation.query.go`
- `internal/app/repository/invitation/impl/claim.go`
- `internal/app/repository/invitation/impl/queue.go`
- `internal/app/repository/invitation/impl/transition.go`
- `internal/app/repository/passwordtoken/constants/passwordtoken.query.go`
- `internal/app/repository/passwordtoken/impl/attempts.go`
- `internal/app/repository/passwordtoken/impl/consume.go`
- `internal/app/repository/passwordtoken/impl/inspect.go`
- `internal/app/repository/passwordtoken/impl/invalidate.go`
- `internal/app/repository/passwordtoken/impl/issue.go`
- `internal/app/repository/projectcatalog/constants/role.go`
- `internal/app/repository/projectcatalog/helpers/grants.go`
- `internal/app/repository/projectcatalog/helpers/permissions.go`
- `internal/app/repository/projectcatalog/helpers/role.go`
- `internal/app/repository/projectcatalog/helpers/tenant.go`
- `internal/app/repository/projectcatalog/impl/activation.go`
- `internal/app/repository/projectcatalog/impl/active.go`
- `internal/app/repository/projectcatalog/impl/administrator.go`
- `internal/app/repository/projectcatalog/impl/entitlement.go`
- `internal/app/repository/projectcatalog/impl/features.go`
- `internal/app/repository/projectcatalog/impl/permissions.go`
- `internal/app/repository/rbacprovision/helpers/assignment.go`
- `internal/app/repository/rbacprovision/helpers/catalog.go`
- `internal/app/repository/rbacprovision/helpers/preconditions.go`
- `internal/app/repository/rbacprovision/helpers/receipt.go`
- `internal/app/repository/rbacprovision/helpers/role.go`
- `internal/app/repository/rbacprovision/impl/validation.go`
- `internal/app/repository/role/impl/create.go`
- `internal/app/repository/role/impl/read.go`
- `internal/app/repository/schema/constants/schema.go`
- `internal/app/repository/schema/schema.go`
- `internal/app/repository/session/constants/session.query.go`
- `internal/app/repository/session/impl/create.go`
- `internal/app/repository/session/impl/lock.go`
- `internal/app/repository/session/impl/read.go`
- `internal/app/repository/session/impl/reauthenticate.go`
- `internal/app/repository/session/impl/revoke.go`
- `internal/app/repository/session/impl/rotate.go`
- `internal/app/repository/session/reconciliation.go`
- `internal/app/routes/accountclient.go`
- `internal/app/services/account/errors.go`
- `internal/app/services/account/impl/service.go`
- `internal/app/services/account/operations/personprofile/impl/profile.go`
- `internal/app/services/account/operations/roles/impl/roles.go`
- `internal/app/services/account/operations/search/impl/search.go`
- `internal/app/services/account/operations/setup/eligibility/impl/proof.go`
- `internal/app/services/account/operations/setup/helpers/proof.go`
- `internal/app/services/account/operations/setup/impl/guarded.go`
- `internal/app/services/account/operations/setupstatus/impl/setupstatus.go`
- `internal/app/services/account/operations/setupstatus/setupstatus.go`
- `internal/app/services/account/operations/transition/impl/normalized.go`
- `internal/app/services/account/operations/transition/impl/roles.go`
- `internal/app/services/account/operations/update/helpers/delegation.go`
- `internal/app/services/account/operations/update/helpers/request.go`
- `internal/app/services/accountrole/operations/get/get.go`
- `internal/app/services/accountrole/operations/get/impl/get.go`
- `internal/app/services/accountrole/operations/preview/helpers/preview.go`
- `internal/app/services/accountrole/operations/preview/impl/preview.go`
- `internal/app/services/accountrole/operations/replace/impl/replace.go`
- `internal/app/services/approval/constants/lifetime.go`
- `internal/app/services/approval/operations/cancel/cancel.go`
- `internal/app/services/approval/operations/cancel/impl/cancel.go`
- `internal/app/services/approval/operations/create/chain/chain.go`
- `internal/app/services/approval/operations/create/chain/impl/create.go`
- `internal/app/services/approval/operations/create/create.go`
- `internal/app/services/approval/operations/create/flows/create.go`
- `internal/app/services/approval/operations/create/impl/assignment.go`
- `internal/app/services/approval/operations/create/impl/lifecycle.go`
- `internal/app/services/approval/operations/create/impl/operation.go`
- `internal/app/services/approval/operations/create/impl/permissions.go`
- `internal/app/services/approval/operations/create/strategies/impl/creation.go`
- `internal/app/services/approval/operations/create/strategies/impl/stage_authorize.go`
- `internal/app/services/approval/operations/create/strategies/impl/stage_idempotency.go`
- `internal/app/services/approval/operations/create/strategies/impl/stage_persist.go`
- `internal/app/services/approval/operations/create/strategies/impl/stage_policy.go`
- `internal/app/services/approval/operations/create/strategies/impl/stage_validate.go`
- `internal/app/services/approval/operations/create/strategies/strategy.go`
- `internal/app/services/approval/operations/cutover/impl/executor.go`
- `internal/app/services/approval/operations/cutover/impl/gate.go`
- `internal/app/services/approval/operations/decision/decision.go`
- `internal/app/services/approval/operations/decision/impl/decision.go`
- `internal/app/services/approval/operations/execute/bootstrap/bootstrap.go`
- `internal/app/services/approval/operations/execute/execute.go`
- `internal/app/services/approval/operations/execute/impl/effect.go`
- `internal/app/services/approval/operations/execute/impl/executor.go`
- `internal/app/services/approval/operations/execute/internal/reviewers/impl/reviewers.go`
- `internal/app/services/approval/operations/execute/internal/reviewers/reviewers.go`
- `internal/app/services/approval/operations/execute/internal/snapshot/impl/snapshot.go`
- `internal/app/services/approval/operations/execute/internal/snapshot/snapshot.go`
- `internal/app/services/approval/operations/execute/internal/strategies/impl/effect.go`
- `internal/app/services/approval/operations/execute/internal/strategies/impl/effect_account_lifecycle.go`
- `internal/app/services/approval/operations/execute/internal/strategies/impl/effect_assignment.go`
- `internal/app/services/approval/operations/execute/internal/strategies/impl/effect_lifecycle.go`
- `internal/app/services/approval/operations/execute/internal/strategies/impl/effect_permissions.go`
- `internal/app/services/approval/operations/execute/internal/strategies/impl/effect_role_lifecycle.go`
- `internal/app/services/approval/operations/execute/internal/strategies/strategy.go`
- `internal/app/services/approval/operations/read/bootstrap/bootstrap.go`
- `internal/app/services/approval/operations/read/impl/read.go`
- `internal/app/services/approval/operations/read/internal/count/count.go`
- `internal/app/services/approval/operations/read/internal/count/impl/count.go`
- `internal/app/services/approval/operations/read/internal/detail/detail.go`
- `internal/app/services/approval/operations/read/internal/detail/impl/detail.go`
- `internal/app/services/approval/operations/read/internal/search/impl/search.go`
- `internal/app/services/approval/operations/read/internal/search/search.go`
- `internal/app/services/approval/operations/read/internal/visibility/impl/visibility.go`
- `internal/app/services/approval/operations/read/internal/visibility/visibility.go`
- `internal/app/services/approval/operations/transition/impl/transition.go`
- `internal/app/services/approval/operations/transition/transition.go`
- `internal/app/services/approval/operations/validate/assignment.go`
- `internal/app/services/approval/operations/validate/cancellationactor.go`
- `internal/app/services/approval/operations/validate/permissions.go`
- `internal/app/services/approval/operations/validate/reviewadmission.go`
- `internal/app/services/approval/operations/validate/reviewer.go`
- `internal/app/services/approval/operations/validate/target.go`
- `internal/app/services/authentication/helpers/recovery.go`
- `internal/app/services/authentication/helpers/recoveryeffects.go`
- `internal/app/services/authentication/helpers/rejectedactivity.go`
- `internal/app/services/authentication/helpers/sessionactivity.go`
- `internal/app/services/authentication/operations/changepassword/impl/guarded.go`
- `internal/app/services/authentication/operations/exchange/impl/guarded.go`
- `internal/app/services/authentication/operations/inspectproof/impl/guarded.go`
- `internal/app/services/authentication/operations/inspectproof/impl/inspectproof.go`
- `internal/app/services/authentication/operations/inspectproof/inspectproof.go`
- `internal/app/services/authentication/operations/logout/impl/guarded.go`
- `internal/app/services/authentication/operations/logoutall/impl/guarded.go`
- `internal/app/services/authentication/operations/reauthenticate/impl/guarded.go`
- `internal/app/services/authentication/operations/reconciletenant/impl/worker.go`
- `internal/app/services/authentication/operations/reconciletenant/reconciletenant.go`
- `internal/app/services/authentication/operations/recoveryproof/impl/recoveryproof.go`
- `internal/app/services/authentication/operations/recoveryproof/recoveryproof.go`
- `internal/app/services/authentication/operations/refresh/impl/refresh.go`
- `internal/app/services/authentication/operations/resetpassword/impl/guarded.go`
- `internal/app/services/authentication/operations/revokesession/impl/guarded.go`
- `internal/app/services/authentication/strategies/normal/operations/login/impl/guarded.go`
- `internal/app/services/authentication/strategies/normal/operations/login/impl/login.go`
- `internal/app/services/authorization/operations/effective/effective.go`
- `internal/app/services/authorization/operations/effective/impl/effective.go`
- `internal/app/services/authorization/operations/evaluate/registration.go`
- `internal/app/services/authorization/operations/evaluate/roles.go`
- `internal/app/services/authorization/operations/protect/impl/protect.go`
- `internal/app/services/authorization/operations/require/impl/require.go`
- `internal/app/services/authorization/operations/require/require.go`
- `internal/app/services/authorization/operations/snapshot/impl/actor.go`
- `internal/app/services/authorization/operations/snapshot/impl/snapshot.go`
- `internal/app/services/authorization/operations/snapshot/snapshot.go`
- `internal/app/services/capability/helpers/catalog.go`
- `internal/app/services/capability/operations/catalog/catalog.go`
- `internal/app/services/capability/operations/catalog/impl/catalog.go`
- `internal/app/services/capability/operations/discover/discover.go`
- `internal/app/services/capability/operations/discover/impl/discover.go`
- `internal/app/services/credential/constants/hash.go`
- `internal/app/services/credential/constants/password.go`
- `internal/app/services/credential/errors.go`
- `internal/app/services/credential/helpers/parse.go`
- `internal/app/services/credential/helpers/validation.go`
- `internal/app/services/credential/impl/replace.go`
- `internal/app/services/credential/impl/set.go`
- `internal/app/services/credential/impl/verify.go`
- `internal/app/services/registration/operations/invitation/errors.go`
- `internal/app/services/registration/operations/invitation/helpers/tenant.go`
- `internal/app/services/registration/operations/invitation/impl/approved.go`
- `internal/app/services/registration/operations/invitation/impl/invitation.go`
- `internal/app/services/registration/operations/invitation/impl/suppression.go`
- `internal/app/services/registration/operations/invitation/impl/worker.go`
- `internal/app/services/registration/operations/invitation/internal/codec/codec.go`
- `internal/app/services/registration/operations/invitation/internal/codec/impl/codec.go`
- `internal/app/services/registration/operations/register/constants/status.go`
- `internal/app/services/registration/operations/register/errors.go`
- `internal/app/services/registration/operations/register/impl/normalized.go`
- `internal/app/services/registration/operations/register/strategies/impl/authorize.go`
- `internal/app/services/registration/operations/register/strategies/impl/idempotency.go`
- `internal/app/services/registration/operations/register/strategies/impl/persist.go`
- `internal/app/services/registration/operations/register/strategies/impl/person.go`
- `internal/app/services/registration/operations/register/strategies/impl/registration.go`
- `internal/app/services/registration/operations/register/strategies/impl/resolve.go`
- `internal/app/services/registration/operations/register/strategies/strategy.go`
- `internal/app/services/registry/operations/register/impl/register.go`
- `internal/app/services/registry/operations/register/register.go`
- `internal/app/services/role/helpers/authority.go`
- `internal/app/services/role/operations/lifecycle/impl/lifecycle.go`
- `internal/app/services/role/operations/metadata/helpers/draft.go`
- `internal/app/services/role/operations/metadata/helpers/snapshot.go`
- `internal/app/services/role/operations/metadata/impl/metadata.go`
- `internal/app/services/role/operations/metadata/metadata.go`
- `internal/app/services/role/operations/permissions/helpers/validation.go`
- `internal/app/services/role/operations/permissions/impl/permissions.go`
- `internal/app/services/role/operations/permissions/impl/preview.go`
- `internal/app/services/role/operations/permissions/permissions.go`
- `internal/app/services/role/operations/read/helpers/cursor.go`
- `internal/app/services/role/operations/read/helpers/hydration.go`
- `internal/app/services/role/operations/read/impl/read.go`
- `internal/app/services/role/operations/read/read.go`
- `internal/app/services/security/errors.go`
- `internal/app/services/security/execution/constants/capability.go`
- `internal/app/services/security/execution/sideeffect.go`
- `internal/app/services/security/impl/delegated.go`
- `internal/app/services/security/impl/principal.go`
- `internal/app/services/security/operations/routepolicy/account.go`
- `internal/app/services/security/operations/routepolicy/capability.go`
- `internal/app/services/security/operations/routepolicy/impl/policy.go`
- `internal/app/services/security/operations/routepolicy/routeactions.go`
- `internal/app/services/security/operations/routepolicy/rules.go`
- `internal/app/services/security/principal/recent.go`
- `internal/app/services/security/principal/tenant.go`
- `internal/app/transport/cookies/helpers/csrf.go`
- `internal/app/validators/account/constants/validation.go`
- `internal/app/validators/account/impl/create.go`
- `internal/app/validators/account/impl/search.go`
- `internal/app/validators/account/impl/username.go`
- `internal/app/validators/accountrole/constants.go`
- `internal/app/validators/accountrole/impl/accountrole.go`
- `internal/app/validators/accountrole/replace.go`
- `internal/app/validators/approval/approval.go`
- `internal/app/validators/approval/impl/approval.go`
- `internal/app/validators/approval/policy.go`
- `internal/app/validators/constants/search.go`
- `internal/app/validators/projectcatalog/constants.go`
- `internal/app/validators/projectcatalog/lifecycle.go`
- `internal/app/validators/projectcatalog/ownership.go`
- `internal/app/validators/projectcatalog/prepare.go`
- `internal/app/validators/projectcatalog/provision.go`
- `internal/app/validators/role/constants.go`
- `internal/app/validators/role/draft.go`
- `internal/app/validators/role/errors.go`
- `internal/app/validators/role/impl/role.go`
- `internal/app/validators/role/metadata.go`
- `internal/resources/docs/engineering/identity-refactor-inventory.md`
- `internal/resources/docs/engineering/identity-refactor-plan.md`
- `internal/resources/migrations/constants/migration.go`
- `internal/resources/tests/unit-test/services/accountrole/operations/preview/helpers/preview_test.go`
- `internal/resources/tests/unit-test/services/approval/operations/cutover/impl/gate_test.go`
- `internal/resources/tests/unit-test/services/rbacprovision/operations/cli/helpers/input_test.go`
- `internal/resources/tests/unit-test/services/registration/operations/invitation/helpers/tenant_test.go`
- `internal/resources/tests/unit-test/services/security/operations/routepolicy/impl/policy_test.go`
- `internal/resources/tests/unit-test/strategies/command/rbacprovision/rbacprovision_test.go`
