package impl

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/approval/operations/create/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/approval"
)

type Operation struct {
	locker      authority.Locker
	strategy    strategies.Creation
	authorizer  authorization.Service
	accounts    accountrepo.Reader
	roles       rolerepo.Repository
	assignments accountrole.Repository
	validator   validator.Validator
}

var _ create.Operation = (*Operation)(nil)

func New(locker authority.Locker, strategy strategies.Creation, authorizer authorization.Service, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository, validation validator.Validator) create.Operation {
	if utils.IsNull(locker) || utils.IsNull(strategy) || utils.IsNull(authorizer) ||
		utils.IsNull(accounts) || utils.IsNull(roles) || utils.IsNull(validation) {
		return &Operation{}
	}

	return &Operation{
		locker:      locker,
		strategy:    strategy,
		authorizer:  authorizer,
		accounts:    accounts,
		roles:       roles,
		assignments: assignments,
		validator:   validation,
	}
}

func (operation *Operation) available() bool {
	return utils.IsNotNull(operation) && utils.IsNotNull(operation.locker) && utils.IsNotNull(operation.strategy) &&
		utils.IsNotNull(operation.authorizer) && utils.IsNotNull(operation.accounts) && utils.IsNotNull(operation.roles) &&
		utils.IsNotNull(operation.validator)
}

func (operation *Operation) run(ctx context.Context, flow flows.Create) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) || !operation.available() || utils.IsNull(flow.Validate) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if utils.IsNotEqual(actor.AccountID, flow.Actor.AccountID) || utils.IsNotEqual(actor.TenantID, flow.Actor.TenantID) {
		return entity.ApprovalRequest{}, authorization.ErrForbidden
	}
	var created entity.ApprovalRequest
	err = operation.locker.Run(ctx, flow.Actor.TenantID, func(tx context.Context) error {
		value, _, err := corepipeline.RunService(tx, &flow,
			operation.strategy.Authorize,
			operation.strategy.Idempotency,
			operation.strategy.Validate,
			operation.strategy.ResolvePolicy,
			operation.strategy.Persist,
		)
		created = value
		return err
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return created, nil
}
