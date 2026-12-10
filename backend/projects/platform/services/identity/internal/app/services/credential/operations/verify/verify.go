package verify

import (
	"context"
	"grovehub/libs/core/utils"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/helpers"
)

type VerifyOperation struct{ repository credentialrepo.Repository }

func New(repository credentialrepo.Repository) *VerifyOperation {
	return &VerifyOperation{repository: repository}
}

func (operation *VerifyOperation) Verify(ctx context.Context, accountID, password string) (bool, error) {
	if utils.IsNull(ctx) || operation == nil || utils.IsNull(operation.repository) {
		return false, credential.ErrUnavailable
	}
	value, err := operation.repository.Find(ctx, accountID)
	if err != nil {
		return false, err
	}
	return helpers.VerifyPassword(password, value.PasswordHash)
}
