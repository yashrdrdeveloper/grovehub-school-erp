package impl_test

import (
	"context"
	"errors"
	"testing"

	authdto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
	serviceimpl "grovehub/services/identity/internal/app/services/authentication/operations/login/impl"
)

func TestLoginUnavailableWithoutOperationOrDependencies(t *testing.T) {
	var nilOperation *serviceimpl.LoginOperation
	_, err := nilOperation.Login(context.Background(), authdto.Login{}, "")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("nil operation error = %v, want %v", err, auth.ErrInvalidCredentials)
	}

	_, err = (&serviceimpl.LoginOperation{}).Login(context.Background(), authdto.Login{}, "")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("missing dependencies error = %v, want %v", err, auth.ErrInvalidCredentials)
	}

	_, err = (&serviceimpl.LoginOperation{}).Login(nil, authdto.Login{}, "")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("nil context error = %v, want %v", err, auth.ErrInvalidCredentials)
	}
}
