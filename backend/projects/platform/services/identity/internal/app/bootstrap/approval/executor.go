package approval

import (
	"grovehub/libs/core/utils"
	accountproducer "grovehub/services/identity/internal/app/events/producers/account"
	"grovehub/services/identity/internal/app/events/producers/resource"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	transitionimpl "grovehub/services/identity/internal/app/services/account/operations/transition/impl"
	replaceimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/impl"
	"grovehub/services/identity/internal/app/services/approval"
	cutoverimpl "grovehub/services/identity/internal/app/services/approval/operations/cutover/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	executebootstrap "grovehub/services/identity/internal/app/services/approval/operations/execute/bootstrap"
	"grovehub/services/identity/internal/app/services/authorization"
	protectimpl "grovehub/services/identity/internal/app/services/authorization/operations/protect/impl"
	lifecycleimpl "grovehub/services/identity/internal/app/services/role/operations/lifecycle/impl"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type ExecutorDependencies struct {
	Repository       repo.Repository
	Locker           authority.Locker
	Administrator    authority.AdministratorReader
	Readiness        approvalpolicy.Readiness
	Authorizer       authorization.Service
	Snapshots        authrepo.Repository
	Accounts         accountrepo.Reader
	Roles            rolerepo.Repository
	Assignments      accountrole.Repository
	Status           accountrepo.StatusWriter
	Sessions         sessionrepo.Repository
	RoleLifecycle    rolerepo.LifecycleWriter
	Permissions      rolerepo.DraftPermissionWriter
	AssignmentWriter accountrole.Writer
	Mapper           accountmapper.Mapper
	Events           accountproducer.ChangedProducer
	Audit            resource.Recorder
	Invitations      execute.PendingInvitation
	Gate             routepolicy.ExecutionGate
}

func NewExecutor(input ExecutorDependencies) (approval.Executor, error) {
	if utils.IsNull(input.Repository) || utils.IsNull(input.Locker) || utils.IsNull(input.Administrator) ||
		utils.IsNull(input.Readiness) || utils.IsNull(input.Authorizer) || utils.IsNull(input.Snapshots) ||
		utils.IsNull(input.Accounts) || utils.IsNull(input.Roles) || utils.IsNull(input.Assignments) ||
		utils.IsNull(input.Status) || utils.IsNull(input.Sessions) || utils.IsNull(input.RoleLifecycle) ||
		utils.IsNull(input.Permissions) || utils.IsNull(input.AssignmentWriter) || utils.IsNull(input.Mapper) ||
		utils.IsNull(input.Events) || utils.IsNull(input.Audit) || utils.IsNull(input.Invitations) || utils.IsNull(input.Gate) {
		return nil, authorization.ErrUnavailable
	}
	guard := protectimpl.New(input.Locker, input.Administrator)
	effects := execute.Effects{
		PendingInvitation: input.Invitations,
		Audit:             input.Audit,
		AccountLifecycle:  transitionimpl.NewNormalized(guard, input.Readiness, input.Authorizer, input.Accounts, input.Status, input.Assignments, input.Sessions, input.Mapper, input.Events),
		RoleLifecycle:     lifecycleimpl.New(guard, input.RoleLifecycle),
		Permissions:       input.Permissions,
		Assignment:        replaceimpl.New(guard, input.AssignmentWriter),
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
