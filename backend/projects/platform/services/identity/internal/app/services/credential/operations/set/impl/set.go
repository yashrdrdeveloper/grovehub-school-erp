package impl

import (
	"context"
	"errors"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/helpers"
	set "grovehub/services/identity/internal/app/services/credential/operations/set"
	"time"
)

type SetOperation struct{ repository credentialrepo.Repository }

func New(repository credentialrepo.Repository) set.SetOperation {
	return &SetOperation{repository: repository}
}

func (operation *SetOperation) Set(ctx context.Context, accountID, password string) error {
	if err := helpers.ValidatePassword(password); err != nil {
		return err
	}
	if utils.IsNull(ctx) || operation == nil || utils.IsNull(operation.repository) {
		return credential.ErrUnavailable
	}
	_, err := operation.repository.Find(ctx, accountID)
	if err == nil {
		return credential.ErrAlreadyConfigured
	}
	if !errors.Is(err, credentialrepo.ErrNotFound) {
		return err
	}
	hash, err := helpers.HashPassword(password)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return operation.repository.Create(ctx, entity.PasswordCredential{AccountID: accountID, PasswordHash: hash, Version: 1, CreatedAt: now, UpdatedAt: now, PasswordChangedAt: now})
}
