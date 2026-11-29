package impl

import (
	"encoding/json"

	accountmapper "grovehub/services/identity/internal/app/mappers/account"
)

type Mapper struct{}

var _ accountmapper.Mapper = (*Mapper)(nil)

func New() accountmapper.Mapper {
	return &Mapper{}
}

// secondaryRoles preserves the existing response contract, including non-nil
// empty slices for missing or null stored role lists.
func secondaryRoles(raw json.RawMessage) []string {
	secondary := make([]string, 0)
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &secondary)
	}
	if secondary == nil {
		secondary = make([]string, 0)
	}
	return secondary
}
