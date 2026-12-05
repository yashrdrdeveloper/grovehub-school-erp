package impl

import (
	"grovehub/services/identity/internal/app/constants/persona"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	"grovehub/services/identity/internal/app/mappers/role/helpers"
)

type Mapper struct{}

var _ rolemapper.Mapper = (*Mapper)(nil)

func New() rolemapper.Mapper {
	return &Mapper{}
}

func copyPersonas(values []persona.Code) []persona.Code {
	return helpers.CopyPersonas(values)
}
