package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
)

type Guarded struct {
	base   setup.Operation
	proofs eligibility.ProofRunner
}

var _ setup.Operation = (*Guarded)(nil)

func NewGuarded(base setup.Operation, proofs eligibility.ProofRunner) setup.Operation {
	return &Guarded{base: base, proofs: proofs}
}

func (operation *Guarded) Execute(ctx context.Context, grant string, input dto.Setup) (dto.SetupResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) || utils.IsNull(operation.proofs) {
		return dto.SetupResult{}, tokens.ErrInvalidToken
	}
	// Release the read lock before reserving the independently committed attempt.
	if err := operation.proofs.Run(ctx, grant, authenticationconstants.SetupGrant, func(context.Context, entity.PasswordToken) error { return nil }); err != nil {
		return dto.SetupResult{}, err
	}
	return operation.base.Execute(ctx, grant, input)
}
