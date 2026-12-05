package helpers

import (
	"grovehub/libs/core/utils"
	roledto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
	rolevalidator "grovehub/services/identity/internal/app/validators/role"
)

// ValidatePreview rejects missing permission lists but permits an explicit empty set.
func ValidatePreview(request roledto.PreviewPermissions) error {
	if request.Version < 1 {
		return rolevalidator.ErrInvalidVersion
	}
	if utils.IsNull(request.Codes) {
		return delegation.ErrInvalidSet
	}
	return nil
}
