package impl

import "grovehub/services/identity/internal/app/mappers/accountrole"

type Mapper struct{}

var _ accountrole.Mapper = (*Mapper)(nil)

func New() accountrole.Mapper {
	return &Mapper{}
}
