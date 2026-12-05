package impl

import (
	"context"

	"grovehub/libs/core/utils"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/helpers"
)

func (service *Service) Verify(ctx context.Context, accountID string, password string) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.repository) {
		return false, credential.ErrUnavailable
	}
	credential, err := service.repository.Find(ctx, accountID)
	if err != nil {
		return false, err
	}
	return helpers.VerifyPassword(password, credential.PasswordHash)
}
