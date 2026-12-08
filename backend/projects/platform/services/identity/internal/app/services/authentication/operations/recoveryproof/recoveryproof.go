package recoveryproof

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"

	"grovehub/services/identity/internal/app/entity"
)

// Runner validates stored recovery proofs inside the account authority lock.
type Runner interface {
	Run(ctx context.Context, secret string, purpose authenticationconstants.TokenPurpose, operation func(context.Context, entity.Account) error) error
}
