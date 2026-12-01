// Package helpers owns cursor creation for the Person Search operation.
package helpers

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/entity"
)

// BuildNextCursor encodes only the last item on a page with a successor.
func BuildNextCursor(result coresearch.QueryResult[entity.Person], query coresearch.Query[string], cursor coresearch.CursorPayload) (string, error) {
	if !result.HasNext || utils.IsEmpty(result.Items) {
		return "", nil
	}
	last := result.Items[len(result.Items)-1]
	cursor.Value = PersonCursorValue(last, query.Sort.Field)
	cursor.CursorId = last.GID
	if query.PageNumber > 0 {
		cursor.PageNumber = query.PageNumber + 1
		cursor.RowSize = query.Limit
	}
	return coresearch.EncodeCursor(cursor)
}
