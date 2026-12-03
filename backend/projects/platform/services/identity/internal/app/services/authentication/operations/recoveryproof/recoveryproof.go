package recoveryproof

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

// Runner validates stored recovery proofs inside the account authority lock.
type Runner interface {
	Run(ctx context.Context, secret string, purpose entity.TokenPurpose, operation func(context.Context, entity.Account) error) error
}
