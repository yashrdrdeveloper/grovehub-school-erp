package impl

import (
	"grovehub/services/identity/internal/app/validators/accountrole"
)

// @Validator
type AccountRoleValidator struct{}

var _ accountrole.Validator = (*AccountRoleValidator)(nil)

func NewAccountRoleValidator() accountrole.Validator {
	return &AccountRoleValidator{}
}
