package impl

import (
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	"grovehub/services/identity/internal/app/mappers/role/helpers"
)

type Mapper struct{}

var _ rolemapper.Mapper = (*Mapper)(nil)

func New() rolemapper.Mapper {
	return &Mapper{}
}

func copyPersonas(values []authconstants.PersonaCode) []authconstants.PersonaCode {
	return helpers.CopyPersonas(values)
}
