package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/helpers"
)

func (service *Service) Set(ctx context.Context, accountID string, password string) error {
	if err := helpers.ValidatePassword(password); err != nil {
		return err
	}
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.repository) {
		return credential.ErrUnavailable
	}
	_, err := service.repository.Find(ctx, accountID)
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
	return service.repository.Create(ctx, entity.PasswordCredential{
		AccountID:         accountID,
		PasswordHash:      hash,
		Version:           1,
		CreatedAt:         now,
		UpdatedAt:         now,
		PasswordChangedAt: now,
	})
}
