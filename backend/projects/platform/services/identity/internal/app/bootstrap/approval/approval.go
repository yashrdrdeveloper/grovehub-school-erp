package approval

import (
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval"
	approvalimpl "grovehub/services/identity/internal/app/services/approval/impl"
	cancelimpl "grovehub/services/identity/internal/app/services/approval/operations/cancel/impl"
	chainimpl "grovehub/services/identity/internal/app/services/approval/operations/create/chain/impl"
	createimpl "grovehub/services/identity/internal/app/services/approval/operations/create/impl"
	strategyimpl "grovehub/services/identity/internal/app/services/approval/operations/create/strategies/impl"
	decisionimpl "grovehub/services/identity/internal/app/services/approval/operations/decision/impl"
	transitionimpl "grovehub/services/identity/internal/app/services/approval/operations/transition/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	validatorimpl "grovehub/services/identity/internal/app/validators/approval/impl"
)

type Dependencies struct {
	Repository  repo.Repository
	Locker      authority.Locker
	Authorizer  authorization.Service
	Snapshots   authrepo.Repository
	Accounts    accountrepo.Reader
	Roles       rolerepo.Repository
	Assignments accountrole.Repository
}

// New composes the request mutation service with a shared transition runner.
func New(input Dependencies) (approval.Service, error) {
	if utils.IsNull(input.Repository) || utils.IsNull(input.Locker) || utils.IsNull(input.Authorizer) ||
		utils.IsNull(input.Snapshots) || utils.IsNull(input.Accounts) || utils.IsNull(input.Roles) || utils.IsNull(input.Assignments) {
		return nil, authorization.ErrUnavailable
	}

	creation := chainimpl.New(input.Locker, strategyimpl.New(input.Repository, input.Authorizer))
	transition := transitionimpl.New(input.Repository, input.Locker)
	return approvalimpl.New(
		createimpl.New(creation, input.Authorizer, input.Accounts, input.Roles, input.Assignments, validatorimpl.New()),
		decisionimpl.New(input.Repository, transition, input.Snapshots, validatorimpl.New()),
		cancelimpl.New(input.Repository, transition, input.Snapshots, validatorimpl.New()),
	), nil
}
