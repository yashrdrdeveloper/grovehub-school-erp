package activity_test

import (
	"strings"
	"testing"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/validators/activity/impl"
)

const validID = "11111111-1111-4111-8111-111111111111"

func TestNormalizeAuditSearch(t *testing.T) {
	q, err := impl.New().Normalize(dto.Search{})
	if err != nil || q.Sort.Field != "occurredAt" || q.Sort.Direction != coresearch.DirectionDescending || q.PageNumber != 0 || q.Limit != coresearch.DefaultRows {
		t.Fatalf("unexpected defaults: %+v, %v", q, err)
	}
	input := dto.Search{
		Scope: "ME",
		Request: coresearch.Request{
			SearchText: "person created",
			PageInfo:   coresearch.PageRequest{PageNumber: 2, RowSize: 10},
			Sort: []coresearch.Sort{
				{Field: "assetType", Direction: coresearch.DirectionAscending},
				{Field: "auditId", Direction: coresearch.DirectionDescending},
			},
			Filters: []coresearch.Filter{
				{Field: "assetId", Operator: coresearch.OperatorEquals, Values: []string{validID}},
				{Field: "operation", Operator: coresearch.OperatorEquals, Values: []string{" CREATE "}},
				{Field: "occurredAt", Operator: coresearch.OperatorGTE, Values: []string{"2026-11-30T00:00:00Z"}},
			},
		},
	}
	q, err = impl.New().Normalize(input)
	if err != nil || q.Offset != 10 || q.PageNumber != 2 || q.Limit != 10 || len(q.Filters) != 3 || len(q.SecondarySorts) != 1 || len(q.SearchTerms) != 2 {
		t.Fatalf("unexpected normalized search: %+v, %v", q, err)
	}
	if q.Filters[1].Values[0] != "CREATE" {
		t.Fatal("filter not normalized")
	}
}

func TestRejectInvalidAuditSearch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*dto.Search)
	}{
		{"foreign scope", func(s *dto.Search) { s.Scope = "OTHER" }},
		{"long text", func(s *dto.Search) { s.SearchText = strings.Repeat("x", 257) }},
		{"too many terms", func(s *dto.Search) { s.SearchText = "a b c d e f g h i j k" }},
		{"negative page", func(s *dto.Search) { s.PageInfo.PageNumber = -1 }},
		{"excessive offset", func(s *dto.Search) { s.PageInfo = coresearch.PageRequest{PageNumber: 100002, RowSize: 1} }},
		{"invalid sort", func(s *dto.Search) {
			s.Sort = []coresearch.Sort{{Field: "secret", Direction: coresearch.DirectionAscending}}
		}},
		{"invalid ID", func(s *dto.Search) {
			s.Filters = []coresearch.Filter{{Field: "auditId", Operator: coresearch.OperatorEquals, Values: []string{"invalid"}}}
		}},
		{"invalid time", func(s *dto.Search) {
			s.Filters = []coresearch.Filter{{Field: "occurredAt", Operator: coresearch.OperatorGTE, Values: []string{"yesterday"}}}
		}},
		{"long filter", func(s *dto.Search) {
			s.Filters = []coresearch.Filter{{Field: "source", Operator: coresearch.OperatorEquals, Values: []string{strings.Repeat("x", 129)}}}
		}},
		{"invalid cursor", func(s *dto.Search) { s.PageInfo.Cursor = "!" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var input dto.Search
			tc.change(&input)
			if _, err := impl.New().Normalize(input); err == nil {
				t.Fatal("invalid search accepted")
			}
		})
	}
}

func TestAuditSearchNumberedCursor(t *testing.T) {
	payload := coresearch.CursorPayload{
		Field: "occurredAt", Direction: coresearch.DirectionDescending,
		Value: "2026-11-30T00:00:00Z", CursorId: validID, PageNumber: 2, RowSize: 10,
	}
	token, err := coresearch.EncodeCursor(payload)
	if err != nil {
		t.Fatal(err)
	}
	input := dto.Search{Request: coresearch.Request{
		PageInfo: coresearch.PageRequest{PageNumber: 2, RowSize: 10, Cursor: token},
	}}
	q, err := impl.New().Normalize(input)
	if err != nil || q.Cursor == nil || q.Cursor.CursorId != validID || q.Offset != 0 {
		t.Fatalf("valid cursor rejected: %+v, %v", q, err)
	}
	input.PageInfo.PageNumber = 3
	if _, err := impl.New().Normalize(input); err == nil {
		t.Fatal("cursor reused for another page")
	}
}
