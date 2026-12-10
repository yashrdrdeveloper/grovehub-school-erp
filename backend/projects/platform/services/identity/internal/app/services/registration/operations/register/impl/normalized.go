package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
	"grovehub/services/identity/internal/app/services/registration/operations/register/helpers"
	"grovehub/services/identity/internal/app/services/registration/operations/register/strategies"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/account"
)

// Operation registers a pending account without assigning privileges.
type Operation struct {
	strategy  strategies.Registration
	validator validator.Validator
	locker    authority.Locker
}

var _ register.Operation = (*Operation)(nil)

func New(strategy strategies.Registration, validator validator.Validator, locker authority.Locker) register.Operation {
	return &Operation{strategy: strategy, validator: validator, locker: locker}
}

// @ChainOfResponsibility
func (operation *Operation) Execute(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	if utils.IsNull(ctx) {
		return dto.CreateResult{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return dto.CreateResult{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) || utils.IsNull(operation.validator) || utils.IsNull(operation.locker) {
		return dto.CreateResult{}, authorization.ErrUnavailable
	}
	request, key, digest, err := helpers.NormalizePending(request, key, operation.validator)
	if err != nil {
		return dto.CreateResult{}, err
	}
	flow := &flows.Register{Request: request, Actor: actor, Key: key, Digest: digest}
	var result dto.CreateResult
	err = operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		var err error
		result, _, err = corepipeline.RunService(tx, flow,
			operation.strategy.Authorize,
			operation.strategy.Idempotency,
			operation.strategy.ResolvePerson,
			operation.strategy.Persist,
		)
		return err
	})
	if err != nil {
		return dto.CreateResult{}, err
	}
	return result, nil
}
