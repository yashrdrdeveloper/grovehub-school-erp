package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/helpers"
)

func (service *Service) Replace(ctx context.Context, accountID string, password string) error {
	if err := helpers.ValidatePassword(password); err != nil {
		return err
	}
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.repository) {
		return credential.ErrUnavailable
	}
	credential, err := service.repository.Find(ctx, accountID)
	if err != nil {
		return err
	}
	hash, err := helpers.HashPassword(password)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	credential.Version++
	credential.PasswordHash = hash
	credential.PasswordChangedAt = now
	credential.UpdatedAt = now
	return service.repository.Update(ctx, credential)
}
