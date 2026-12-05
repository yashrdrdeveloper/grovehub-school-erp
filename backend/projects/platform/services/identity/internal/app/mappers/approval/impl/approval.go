package impl

import (
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
)

type Mapper struct{}

var _ approvalmapper.Mapper = (*Mapper)(nil)

func New() approvalmapper.Mapper {
	return &Mapper{}
}
