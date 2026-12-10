package impl

import (
	"context"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// @Strategy
type Effect struct {
	authorizer  authorization.Service
	accounts    accountrepo.Reader
	roles       rolerepo.Repository
	assignments accountrole.Repository
	effects     execute.Effects
}

var _ strategies.Effect = (*Effect)(nil)

func New(authorizer authorization.Service, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository, effects execute.Effects) strategies.Effect {
	if utils.IsNull(authorizer) || utils.IsNull(accounts) || utils.IsNull(roles) {
		return nil
	}
	return &Effect{authorizer: authorizer, accounts: accounts, roles: roles, assignments: assignments, effects: effects}
}

func (strategy *Effect) Prepare(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error) {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(strategy.authorizer) || utils.IsNull(strategy.accounts) || utils.IsNull(strategy.roles) {
		return nil, authorization.ErrUnavailable
	}

	switch request.RequestType {
	case kind.AccountLifecycleChange, kind.RoleLifecycleChange:
		return strategy.prepareLifecycle(ctx, actor, request)
	case kind.RolePermissionChange:
		return strategy.preparePermissions(ctx, actor, request)
	case kind.RoleAssignmentChange:
		return strategy.prepareAssignment(ctx, actor, request)
	default:
		return nil, repo.ErrInvalid
	}
}
