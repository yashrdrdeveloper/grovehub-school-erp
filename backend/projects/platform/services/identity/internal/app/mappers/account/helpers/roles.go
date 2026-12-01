package helpers

import (
	"encoding/json"

	"grovehub/libs/core/utils"
)

// SecondaryRoles preserves non-nil empty lists for missing or null stored roles.
func SecondaryRoles(raw json.RawMessage) []string {
	secondary := make([]string, 0)
	if utils.IsNotEmpty(raw) {
		_ = json.Unmarshal(raw, &secondary)
	}
	if utils.IsNull(secondary) {
		secondary = make([]string, 0)
	}
	return secondary
}
