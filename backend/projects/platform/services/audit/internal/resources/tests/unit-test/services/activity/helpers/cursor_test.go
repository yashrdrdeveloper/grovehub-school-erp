package helpers_test

import (
	"testing"
	"time"

	coresearch "grovehub/libs/core/search"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/services/activity/helpers"
)

func TestNextCursorSortValues(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 30, 0, 0, time.UTC)
	item := entity.Activity{
		AuditID:   "11111111-1111-4111-8111-111111111111",
		AssetType: "PERSON", Operation: "CREATE", Source: "identity", AuditType: "CREATED",
		OccurredAt: now, IngestedAt: now.Add(time.Minute),
	}
	for _, tc := range []struct{ field, value string }{
		{"auditId", item.AuditID},
		{"assetType", item.AssetType},
		{"operation", item.Operation},
		{"source", item.Source},
		{"auditType", item.AuditType},
		{"occurredAt", item.OccurredAt.Format(time.RFC3339Nano)},
		{"ingestedAt", item.IngestedAt.Format(time.RFC3339Nano)},
	} {
		t.Run(tc.field, func(t *testing.T) {
			q := coresearch.Query[string]{
				Sort: coresearch.QuerySort{Field: tc.field, Direction: coresearch.DirectionAscending},
				SecondarySorts: []coresearch.QuerySort{
					{Field: "source", Direction: coresearch.DirectionDescending},
				},
				PageNumber: 2, Limit: 10,
			}
			token, err := helpers.NextCursor(q, coresearch.PageRequest{PageNumber: 2, RowSize: 10}, item)
			if err != nil {
				t.Fatal(err)
			}
			p, err := coresearch.DecodeCursor(token)
			if err != nil || p.Field != tc.field || p.Value != tc.value || p.CursorId != item.AuditID ||
				p.PageNumber != 3 || p.RowSize != 10 || len(p.SecondaryValues) != 1 || p.SecondaryValues[0] != item.Source {
				t.Fatalf("incorrect cursor: %+v, %v", p, err)
			}
			token, err = helpers.NextCursor(q, coresearch.PageRequest{}, item)
			if err != nil {
				t.Fatal(err)
			}
			p, err = coresearch.DecodeCursor(token)
			if err != nil || p.PageNumber != 0 || p.RowSize != 0 {
				t.Fatalf("incorrect unnumbered cursor: %+v, %v", p, err)
			}
		})
	}
}
