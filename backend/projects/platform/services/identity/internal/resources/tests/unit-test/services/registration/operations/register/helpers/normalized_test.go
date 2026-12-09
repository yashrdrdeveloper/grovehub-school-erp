package helpers_test

import (
	"errors"
	"testing"

	dto "grovehub/services/identity/internal/app/dto/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/registration/operations/register/helpers"
	"grovehub/services/identity/internal/app/validators/account/constants"
	validatorimpl "grovehub/services/identity/internal/app/validators/account/impl"
)

func TestNormalizePendingPreservesCreateErrorPrecedence(t *testing.T) {
	validator := validatorimpl.New()
	t.Run("privilege request conflicts before field validation", func(t *testing.T) {
		_, _, _, err := helpers.NormalizePending(dto.Create{Email: "bad", RoleAssignment: &dto.RoleAssignment{PrimaryRoleID: "role"}}, "key", validator)
		if !errors.Is(err, accountrepo.ErrConflict) {
			t.Fatalf("expected conflict to precede field errors, got %v", err)
		}
	})
	t.Run("email normalization precedes name validation", func(t *testing.T) {
		_, _, _, err := helpers.NormalizePending(dto.Create{Email: "bad"}, "key", validator)
		if !errors.Is(err, constants.ErrInvalidEmail) {
			t.Fatalf("expected invalid email, got %v", err)
		}
	})
	t.Run("form validation precedes idempotency validation", func(t *testing.T) {
		_, _, _, err := helpers.NormalizePending(dto.Create{Email: "user@example.test", Person: dto.PersonNames{FirstName: " ", LastName: "Name"}}, "", validator)
		if !errors.Is(err, constants.ErrInvalidRegistration) {
			t.Fatalf("expected invalid registration, got %v", err)
		}
	})
}
