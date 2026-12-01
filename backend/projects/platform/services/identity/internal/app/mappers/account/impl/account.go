package impl

import (
	"encoding/json"

	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	"grovehub/services/identity/internal/app/mappers/account/helpers"
)

type Mapper struct{}

var _ accountmapper.Mapper = (*Mapper)(nil)

func New() accountmapper.Mapper {
	return &Mapper{}
}

// secondaryRoles is the local expression adapter required by @Mapping.
func secondaryRoles(raw json.RawMessage) []string {
	return helpers.SecondaryRoles(raw)
}
