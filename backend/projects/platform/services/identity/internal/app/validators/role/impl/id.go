package impl

import "grovehub/services/identity/internal/app/validators/role/helpers"

func (*RoleValidator) NormalizeID(value string) (string, error) {
	return helpers.NormalizeID(value)
}
