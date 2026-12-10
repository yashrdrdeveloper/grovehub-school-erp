package bootstrap

import (
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	executorimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/impl"
	reviewerimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/internal/reviewers/impl"
	snapshotimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/internal/snapshot/impl"
	strategyimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/internal/strategies/impl"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	validatorimpl "grovehub/services/identity/internal/app/validators/approval/impl"
)

type Dependencies struct {
	Repository  repo.Repository
	Locker      authority.Locker
	Guard       authority.Guard
	Readiness   approvalpolicy.Readiness
	Authorizer  authorization.Service
	Snapshots   authrepo.Repository
	Accounts    accountrepo.Reader
	Roles       rolerepo.Repository
	Assignments accountrole.Repository
	Effects     execute.Effects
}

// New composes private executor operations without exposing internal packages.
func New(input Dependencies) approval.Executor {
	return executorimpl.New(
		input.Repository,
		input.Locker,
		input.Guard,
		input.Readiness,
		strategyimpl.New(input.Authorizer, input.Accounts, input.Roles, input.Assignments, input.Effects),
		snapshotimpl.New(input.Roles, input.Assignments),
		reviewerimpl.New(input.Repository, input.Snapshots),
		input.Effects.Audit,
		input.Effects.ApprovalEvents,
		validatorimpl.New(),
	)
}
