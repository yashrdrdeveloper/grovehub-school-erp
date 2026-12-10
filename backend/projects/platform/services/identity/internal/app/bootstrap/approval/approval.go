package approval

import (
	"grovehub/libs/core/utils"
	producer "grovehub/services/identity/internal/app/events/producers/approval"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	decisionrepo "grovehub/services/identity/internal/app/repository/approvaldecision"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	steprepo "grovehub/services/identity/internal/app/repository/approvalrequeststep"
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
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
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
	Steps       steprepo.Repository
	Decisions   decisionrepo.Repository
	Events      producer.Recorder
}

// New composes the request mutation service with a shared transition runner.
func New(input Dependencies) (approval.Service, error) {
	if utils.IsNull(input.Repository) || utils.IsNull(input.Locker) || utils.IsNull(input.Authorizer) ||
		utils.IsNull(input.Snapshots) || utils.IsNull(input.Accounts) || utils.IsNull(input.Roles) || utils.IsNull(input.Assignments) || utils.IsNull(input.Steps) || utils.IsNull(input.Decisions) || utils.IsNull(input.Events) {
		return nil, authorization.ErrUnavailable
	}

	creation := chainimpl.New(input.Locker, strategyimpl.New(input.Repository, input.Authorizer, input.Steps, input.Events))
	transition := transitionimpl.New(input.Repository, input.Locker, input.Events)
	return approvalimpl.New(
		createimpl.New(creation, input.Authorizer, input.Accounts, input.Roles, input.Assignments, validatorimpl.New()),
		decisionimpl.New(input.Repository, transition, input.Snapshots, validatorimpl.New(), input.Decisions),
		cancelimpl.New(input.Repository, transition, input.Snapshots, validatorimpl.New()),
	), nil
}
