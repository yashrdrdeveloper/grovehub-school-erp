package impl

import (
	"context"
	"grovehub/libs/core/utils"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/helpers"
	replace "grovehub/services/identity/internal/app/services/credential/operations/replace"
	"time"
)

type ReplaceOperation struct{ repository credentialrepo.Repository }

func New(repository credentialrepo.Repository) replace.ReplaceOperation {
	return &ReplaceOperation{repository: repository}
}

func (operation *ReplaceOperation) Replace(ctx context.Context, accountID, password string) error {
	if err := helpers.ValidatePassword(password); err != nil {
		return err
	}
	if utils.IsNull(ctx) || operation == nil || utils.IsNull(operation.repository) {
		return credential.ErrUnavailable
	}
	value, err := operation.repository.Find(ctx, accountID)
	if err != nil {
		return err
	}
	hash, err := helpers.HashPassword(password)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	value.Version++
	value.PasswordHash = hash
	value.PasswordChangedAt = now
	value.UpdatedAt = now
	return operation.repository.Update(ctx, value)
}
