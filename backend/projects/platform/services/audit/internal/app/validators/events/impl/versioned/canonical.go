package versioned

import (
	"bytes"
	"encoding/json"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/validators/events"
)

func canonicalize(data json.RawMessage) (json.RawMessage, error) {
	// Canonicalize object ordering without losing integer precision.
	var details map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if !json.Valid(data) || decoder.Decode(&details) != nil || utils.IsNull(details) {
		return nil, events.ErrInvalidEvent
	}
	projected, err := json.Marshal(details)
	if err != nil {
		return nil, events.ErrInvalidEvent
	}

	return projected, nil
}
