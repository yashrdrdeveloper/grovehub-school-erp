package helpers

import (
	"grovehub/libs/core/utils"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	roledto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
)

// ValidatePreview rejects missing permission lists but permits an explicit empty set.
func ValidatePreview(request roledto.PreviewPermissions) error {
	if request.Version < 1 {
		return apperrors.ErrInvalidRoleVersion
	}
	if utils.IsNull(request.Codes) {
		return delegation.ErrInvalidSet
	}
	return nil
}
