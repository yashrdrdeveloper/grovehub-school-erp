package authentication_test

import (
	"errors"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	validatorimpl "grovehub/services/identity/internal/app/validators/authentication/impl"
)

func TestAuthenticationRules(t *testing.T) {
	validator := validatorimpl.New()
	t.Run("login normalizes the identifier without changing the secret", func(t *testing.T) {
		input := authdto.Login{Identifier: "  User@Example.COM ", Password: " secret "}
		got, err := coreannotation.Process(input, validator.LoginRules())
		if err != nil || got.Identifier != "user@example.com" || got.Password != input.Password {
			t.Fatalf("unexpected login input: %#v, %v", got, err)
		}
	})
	t.Run("login keeps the invalid credentials identity", func(t *testing.T) {
		_, err := coreannotation.Process(authdto.Login{Identifier: "user", Password: "secret"}, validator.LoginRules())
		if !errors.Is(err, apperrors.ErrInvalidCredentials) {
			t.Fatalf("expected invalid credentials, got %v", err)
		}
	})
	t.Run("forgot password normalizes email and rejects malformed input", func(t *testing.T) {
		got, err := coreannotation.Process(authdto.ForgotPassword{Email: "  USER@Example.COM "}, validator.ForgotRules())
		if err != nil || got.Email != "user@example.com" {
			t.Fatalf("unexpected recovery input: %#v, %v", got, err)
		}
		_, err = coreannotation.Process(authdto.ForgotPassword{Email: "invalid"}, validator.ForgotRules())
		if !errors.Is(err, apperrors.ErrInvalidCredentials) {
			t.Fatalf("expected malformed recovery input rejection, got %v", err)
		}
	})
}
