package authentication

import (
	"errors"

	apperrors "grovehub/services/identity/internal/app/errors"
)

var (
	ErrInvalidCredentials        = apperrors.ErrInvalidCredentials
	ErrInvalidRefreshToken       = errors.New("invalid refresh token")
	ErrInvalidProofPurpose       = errors.New("invalid proof purpose")
	ErrInvalidProof              = errors.New("invalid proof")
	ErrExpiredProof              = errors.New("invalid or expired proof")
	ErrInvalidResetGrant         = errors.New("invalid reset grant")
	ErrInvalidAccountStatus      = errors.New("invalid account status")
	ErrInvalidSessionID          = errors.New("invalid session ID")
	ErrInvalidSecretSize         = errors.New("invalid secret size")
	ErrInvalidCredentialEncoding = errors.New("invalid credential")
)
