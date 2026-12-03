package impl

import (
	"context"

	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/authentication"
)

func (service *RecoveryGuard) Exchange(ctx context.Context, secret string, purpose string) (authentication.Grant, error) {
	if purpose != authconstants.RecoveryPurpose {
		return service.delegate.Exchange(ctx, secret, purpose)
	}
	var result authentication.Grant
	err := service.runProof(ctx, secret, entity.PasswordReset, func(tx context.Context, _ entity.Account) error {
		var err error
		result, err = service.delegate.Exchange(tx, secret, purpose)
		return err
	})
	if err != nil {
		return authentication.Grant{}, err
	}
	return result, nil
}
