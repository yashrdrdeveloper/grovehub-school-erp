package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/account/operations/resend"
	"grovehub/services/identity/internal/app/services/authorization"
	registrationresend "grovehub/services/identity/internal/app/services/registration/operations/resend"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
)

type Guarded struct {
	policy routepolicy.Authorizer
	gate   routepolicy.ExecutionGate
	resend registrationresend.Operation
}

var _ resend.Operation = (*Guarded)(nil)

func New(policy routepolicy.Authorizer, gate routepolicy.ExecutionGate, operation registrationresend.Operation) resend.Operation {
	return &Guarded{policy: policy, gate: gate, resend: operation}
}

func (operation *Guarded) Resend(ctx context.Context, id string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.policy) {
		return authorization.ErrUnavailable
	}
	if err := operation.policy.Authorize(ctx, routepolicyconstants.AccountResend); err != nil {
		return err
	}
	if utils.IsNull(operation.gate) {
		return authorization.ErrForbidden
	}
	if err := operation.gate.Require(ctx); err != nil {
		return err
	}
	if utils.IsNull(operation.resend) {
		return authorization.ErrUnavailable
	}
	return operation.resend.Execute(ctx, id)
}
