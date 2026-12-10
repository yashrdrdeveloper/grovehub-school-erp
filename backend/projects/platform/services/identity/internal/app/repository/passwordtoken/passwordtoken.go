package passwordtoken

import (
	"context"
	"errors"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	"time"

	"grovehub/services/identity/internal/app/entity"
)

var ErrInvalidToken = errors.New("invalid or expired token")
var ErrAttemptsExceeded = errors.New("setup attempts exhausted")
var ErrResetAttemptsExceeded = errors.New("password reset attempts exhausted")

// @Repository entity=PasswordToken
type Repository interface {
	Issue(ctx context.Context, token entity.PasswordToken) error
	Consume(ctx context.Context, hash string, purpose authenticationconstants.TokenPurpose, now time.Time) (string, error)
	Inspect(ctx context.Context, hash string, purpose authenticationconstants.TokenPurpose, now time.Time) (entity.PasswordToken, error)
	ReserveSetupAttempt(ctx context.Context, hash string, now time.Time) error
	ReserveResetAttempt(ctx context.Context, hash string, now time.Time) error
	Invalidate(ctx context.Context, accountID string, purpose authenticationconstants.TokenPurpose) error
}
