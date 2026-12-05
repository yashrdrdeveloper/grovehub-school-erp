package helpers

import (
	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/foundation/internal/app/constants/search"
)

// Resource-owned sort field allowlist. Generic cursor validators are in core.
var personSortFields = map[string]coresearch.CursorValueValidator{
	searchfield.GID:       coresearch.ValidateUUIDv7Cursor,
	searchfield.FirstName: coresearch.ValidateNonEmptyCursor,
	searchfield.LastName:  coresearch.ValidateNonEmptyCursor,
	searchfield.CreatedAt: coresearch.ValidateTimeCursor,
	searchfield.UpdatedAt: coresearch.ValidateTimeCursor,
}
