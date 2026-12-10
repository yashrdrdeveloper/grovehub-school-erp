package credential

import (
	"context"
	"errors"
)

var (
	ErrInvalidPasswordLength = errors.New("invalid password length")
	ErrAlreadyConfigured     = errors.New("password already configured")
	ErrUnavailable           = errors.New("credential service unavailable")
	ErrInvalidPasswordHash   = errors.New("invalid password hash")
)

type Service interface {
	Set(context.Context, string, string) error
	Verify(context.Context, string, string) (bool, error)
	Replace(context.Context, string, string) error
}
