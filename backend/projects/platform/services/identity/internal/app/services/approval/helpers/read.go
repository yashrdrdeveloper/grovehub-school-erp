package helpers

import (
	"time"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

func Hydrate(query coresearch.Query[string], rows coresearch.QueryResult[dto.Summary]) (coresearch.Result[dto.Summary], error) {
	result := coresearch.Result[dto.Summary]{Items: rows.Items, PageInfo: coresearch.NewPageResponse(query, rows)}
	if !rows.HasNext || utils.IsEmpty(rows.Items) {
		return result, nil
	}
	last := rows.Items[len(rows.Items)-1]
	payload := coresearch.CursorPayload{Field: query.Sort.Field, Direction: query.Sort.Direction, Value: sortValue(last, query.Sort.Field), CursorId: last.RequestID}
	if query.PageNumber > 0 {
		payload.PageNumber = query.PageNumber + 1
		payload.RowSize = query.Limit
	}
	for _, rule := range query.SecondarySorts {
		payload.SecondarySorts = append(payload.SecondarySorts, coresearch.Sort{Field: rule.Field, Direction: rule.Direction})
		payload.SecondaryValues = append(payload.SecondaryValues, sortValue(last, rule.Field))
	}
	cursor, err := coresearch.EncodeCursor(payload)
	if err != nil {
		return coresearch.Result[dto.Summary]{}, err
	}
	result.PageInfo.NextCursor = cursor
	return result, nil
}

func sortValue(row dto.Summary, field string) string {
	switch field {
	case searchfield.RequestID:
		return row.RequestID
	case searchfield.RequestType:
		return string(row.RequestType)
	case searchfield.Status:
		return string(row.Status)
	case searchfield.UpdatedAt:
		return row.UpdatedAt.UTC().Format(time.RFC3339Nano)
	case searchfield.ExpiresAt:
		return row.ExpiresAt.UTC().Format(time.RFC3339Nano)
	default:
		return row.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
}
