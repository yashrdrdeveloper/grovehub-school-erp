package helpers

import (
	"github.com/google/uuid"

	coreutils "grovehub/libs/core/utils"
	apperrors "grovehub/services/identity/internal/app/constants/error"
)

func NormalizeID(value string) (string, error) {
	identifier, err := uuid.Parse(value)
	if err != nil || coreutils.IsEqual(identifier, uuid.Nil) {
		return "", apperrors.ErrInvalidRoleID
	}
	return identifier.String(), nil
}
