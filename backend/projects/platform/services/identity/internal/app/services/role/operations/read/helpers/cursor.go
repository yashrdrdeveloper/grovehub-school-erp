package helpers

import (
	"time"

	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	"grovehub/services/identity/internal/app/entity"
)

// EncodeNextCursor preserves all primary and secondary sort values.
func EncodeNextCursor(query coresearch.Query[string], last entity.Role) (string, error) {
	payload := coresearch.CursorPayload{
		Field: query.Sort.Field, Direction: query.Sort.Direction,
		Value: sortValue(last, query.Sort.Field), CursorId: last.RoleID,
	}
	if query.PageNumber > 0 {
		payload.PageNumber = query.PageNumber + 1
		payload.RowSize = query.Limit
	}
	for _, rule := range query.SecondarySorts {
		payload.SecondarySorts = append(payload.SecondarySorts, coresearch.Sort{Field: rule.Field, Direction: rule.Direction})
		payload.SecondaryValues = append(payload.SecondaryValues, sortValue(last, rule.Field))
	}
	return coresearch.EncodeCursor(payload)
}

func sortValue(role entity.Role, field string) string {
	switch field {
	case searchfield.RoleID:
		return role.RoleID
	case searchfield.Name:
		return role.NormalizedName
	case searchfield.Status:
		return string(role.Status)
	case searchfield.UpdatedAt:
		return role.UpdatedAt.UTC().Format(time.RFC3339Nano)
	default:
		return role.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
}
