package credential

import (
	"errors"
	"grovehub/services/identity/internal/app/services/credential/operations/replace"
	"grovehub/services/identity/internal/app/services/credential/operations/set"
	"grovehub/services/identity/internal/app/services/credential/operations/verify"
)

var (
	ErrInvalidPasswordLength = errors.New("invalid password length")
	ErrAlreadyConfigured     = errors.New("password already configured")
	ErrUnavailable           = errors.New("credential service unavailable")
	ErrInvalidPasswordHash   = errors.New("invalid password hash")
)

type Service interface {
	set.SetOperation
	verify.VerifyOperation
	replace.ReplaceOperation
}
