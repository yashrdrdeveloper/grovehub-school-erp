package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	"time"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	"grovehub/services/identity/internal/app/services/account/operations/setupstatus"
)

type Operation struct {
	proofs eligibility.ProofRunner
}

var _ setupstatus.Operation = (*Operation)(nil)

func New(proofs eligibility.ProofRunner) setupstatus.Operation {
	return &Operation{proofs: proofs}
}

func (operation *Operation) Execute(ctx context.Context, grant string) (dto.SetupStatusResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.proofs) {
		return dto.SetupStatusResult{}, tokens.ErrInvalidToken
	}
	var result dto.SetupStatusResult
	err := operation.proofs.Run(ctx, grant, authenticationconstants.SetupGrant, func(_ context.Context, proof entity.PasswordToken) error {
		remaining := int(time.Until(proof.ExpiresAt).Seconds())
		if remaining < 1 {
			return tokens.ErrInvalidToken
		}
		result = dto.SetupStatusResult{Verified: true, ExpiresIn: remaining}
		return nil
	})
	return result, err
}
