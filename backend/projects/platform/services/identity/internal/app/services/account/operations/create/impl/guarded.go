package impl

import (
	"context"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account/operations/create"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
)

type Guarded struct {
	policy       routepolicy.Authorizer
	gate         routepolicy.ExecutionGate
	registration register.Operation
}

var _ create.Operation = (*Guarded)(nil)

func New(policy routepolicy.Authorizer, gate routepolicy.ExecutionGate, registration register.Operation) create.Operation {
	return &Guarded{policy: policy, gate: gate, registration: registration}
}

func (operation *Guarded) Create(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.policy) {
		return dto.CreateResult{}, authorization.ErrUnavailable
	}
	if err := operation.policy.Authorize(ctx, routepolicyconstants.AccountCreate); err != nil {
		return dto.CreateResult{}, err
	}
	if utils.IsNull(operation.gate) {
		return dto.CreateResult{}, authorization.ErrForbidden
	}
	if err := operation.gate.Require(ctx); err != nil {
		return dto.CreateResult{}, err
	}
	if utils.IsNull(operation.registration) {
		return dto.CreateResult{}, authorization.ErrUnavailable
	}
	return operation.registration.Execute(ctx, request, key)
}
