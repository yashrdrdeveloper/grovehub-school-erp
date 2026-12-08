package impl

import (
	"grovehub/services/identity/internal/app/validators/role"
)

// @Validator
type RoleValidator struct{}

var _ role.Validator = (*RoleValidator)(nil)

func NewRoleValidator() role.Validator {
	return &RoleValidator{}
}
