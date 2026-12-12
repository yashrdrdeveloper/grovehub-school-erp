package approval

import (
	"grovehub/libs/core/utils"
	accountproducer "grovehub/services/identity/internal/app/events/producers/account"
	approvalproducer "grovehub/services/identity/internal/app/events/producers/approval"
	"grovehub/services/identity/internal/app/events/producers/resource"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	tenantfeature "grovehub/services/identity/internal/app/repository/tenantfeature"
	transitionimpl "grovehub/services/identity/internal/app/services/account/operations/transition/impl"
	replaceoperationimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/impl"
	replaceimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/strategies/impl"
	"grovehub/services/identity/internal/app/services/approval"
	cutoverimpl "grovehub/services/identity/internal/app/services/approval/operations/cutover/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	executebootstrap "grovehub/services/identity/internal/app/services/approval/operations/execute/bootstrap"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	protectimpl "grovehub/services/identity/internal/app/services/authorization/operations/protect/impl"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	lifecycleimpl "grovehub/services/identity/internal/app/services/role/operations/lifecycle/impl"
	permissionsimpl "grovehub/services/identity/internal/app/services/role/operations/permissions/impl"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	rolevalidatorimpl "grovehub/services/identity/internal/app/validators/role/impl"
)

type ExecutorDependencies struct {
	Repository              repo.Repository
	Locker                  authority.Locker
	Administrator           authority.AdministratorReader
	Readiness               approvalpolicy.Readiness
	Authorizer              authorization.Service
	Snapshots               authrepo.Repository
	Accounts                accountrepo.Reader
	Roles                   rolerepo.Repository
	Assignments             accountrole.Repository
	AccountAssignmentLock   accountrepo.AssignmentLocker
	RoleCandidateLock       rolerepo.CandidateLocker
	RoleStates              rolerepo.StateLocker
	RoleAssignmentCounter   accountrole.RoleAssignmentCounter
	TenantFeatures          tenantfeature.Reader
	AccountVersionWriter    accountrepo.VersionWriter
	AssignmentRows          accountrole.AssignmentWriter
	TenantPermissions       permissionrepo.TenantCatalogReader
	Status                  accountrepo.StatusWriter
	Sessions                sessionrepo.Repository
	RoleLifecycle           rolerepo.LifecycleWriter
	RoleGrants              rolepermissionrepo.Repository
	PermissionVersionWriter rolerepo.DraftPermissionVersionWriter
	Mapper                  accountmapper.Mapper
	Events                  accountproducer.ChangedProducer
	ApprovalEvents          approvalproducer.Recorder
	Audit                   resource.Recorder
	Invitations             execute.PendingInvitation
	Gate                    routepolicy.ExecutionGate
}

func NewExecutor(input ExecutorDependencies) (approval.Executor, error) {
	if utils.IsNull(input.Repository) || utils.IsNull(input.Locker) || utils.IsNull(input.Administrator) ||
		utils.IsNull(input.Readiness) || utils.IsNull(input.Authorizer) || utils.IsNull(input.Snapshots) ||
		utils.IsNull(input.Accounts) || utils.IsNull(input.Roles) || utils.IsNull(input.Assignments) ||
		utils.IsNull(input.Status) || utils.IsNull(input.Sessions) || utils.IsNull(input.RoleLifecycle) ||
		utils.IsNull(input.RoleGrants) || utils.IsNull(input.PermissionVersionWriter) || utils.IsNull(input.AssignmentRows) || utils.IsNull(input.AccountAssignmentLock) || utils.IsNull(input.RoleCandidateLock) || utils.IsNull(input.AccountVersionWriter) || utils.IsNull(input.TenantPermissions) || utils.IsNull(input.RoleStates) || utils.IsNull(input.RoleAssignmentCounter) || utils.IsNull(input.TenantFeatures) || utils.IsNull(input.Mapper) ||
		utils.IsNull(input.Events) || utils.IsNull(input.ApprovalEvents) || utils.IsNull(input.Audit) || utils.IsNull(input.Invitations) || utils.IsNull(input.Gate) {
		return nil, authorization.ErrUnavailable
	}
	guard := protectimpl.New(input.Locker, input.Administrator)
	permissionOperation := permissionsimpl.New(input.Roles, input.Authorizer, rolevalidatorimpl.NewRoleValidator(), input.Locker, input.RoleStates, input.RoleAssignmentCounter, input.TenantPermissions, input.RoleGrants, input.PermissionVersionWriter)
	effects := execute.Effects{
		PendingInvitation: input.Invitations,
		Audit:             input.Audit,
		ApprovalEvents:    input.ApprovalEvents,
		AccountLifecycle:  transitionimpl.NewNormalized(guard, input.Readiness, input.Authorizer, input.Accounts, input.Status, input.Assignments, input.Sessions, input.Mapper, input.Events),
		RoleLifecycle:     lifecycleimpl.New(guard, input.RoleStates, input.Roles, input.RoleAssignmentCounter, input.TenantPermissions, input.TenantFeatures, input.RoleLifecycle),
		Permissions:       permissionOperation,
		Assignment:        replaceoperationimpl.New(guard, replaceimpl.New(input.Assignments, input.AccountAssignmentLock, input.RoleCandidateLock, input.AssignmentRows, input.AccountVersionWriter, input.TenantPermissions)),
	}
	executor := executebootstrap.New(executebootstrap.Dependencies{
		Repository:  input.Repository,
		Locker:      input.Locker,
		Guard:       guard,
		Readiness:   input.Readiness,
		Authorizer:  input.Authorizer,
		Snapshots:   input.Snapshots,
		Accounts:    input.Accounts,
		Roles:       input.Roles,
		Assignments: input.Assignments,
		Effects:     effects,
	})
	return cutoverimpl.Wrap(input.Gate, executor), nil
}
