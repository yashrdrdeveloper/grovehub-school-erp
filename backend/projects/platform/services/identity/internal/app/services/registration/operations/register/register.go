package register

import (
	"context"
	"errors"

	accountdto "grovehub/services/identity/internal/app/dto/account"
)

var (
	ErrAmbiguousPerson = errors.New("ambiguous person")
	ErrContactMismatch = errors.New("Foundation contact mismatch")
)

type Operation interface {
	Execute(ctx context.Context, request accountdto.Create, key string) (accountdto.CreateResult, error)
}
