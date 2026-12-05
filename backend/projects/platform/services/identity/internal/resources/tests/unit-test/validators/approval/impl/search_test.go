package impl_test

import (
	"strings"
	"testing"

	coresearch "grovehub/libs/core/search"
	kind "grovehub/services/identity/internal/app/constants/approval"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	"grovehub/services/identity/internal/app/validators/approval/impl"
)

func TestApprovalSearchNormalization(t *testing.T) {
	validator := impl.New()
	request := coresearch.Request{
		SearchText: "approval",
		PageInfo:   coresearch.PageRequest{PageNumber: 2, RowSize: 10},
		Sort:       []coresearch.Sort{{Field: searchfield.Status, Direction: coresearch.DirectionAscending}, {Field: searchfield.CreatedAt, Direction: coresearch.DirectionDescending}},
		Filters: []coresearch.Filter{
			{Field: searchfield.RequestID, Operator: coresearch.OperatorEquals, Values: []string{"AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA"}},
			{Field: searchfield.RequestType, Operator: coresearch.OperatorEquals, Values: []string{string(kind.RoleAssignmentChange)}},
			{Field: searchfield.Status, Operator: coresearch.OperatorEquals, Values: []string{string(kind.Pending)}},
			{Field: searchfield.CreatedAt, Operator: coresearch.OperatorEquals, Values: []string{"2026-01-01T12:00:00+05:30"}},
		},
	}
	got, err := validator.NormalizeSearch(request)
	if err != nil {
		t.Fatal(err)
	}
	if got.Offset != 10 || got.Limit != 10 || got.PageNumber != 2 || got.Sort.Field != searchfield.Status || len(got.SecondarySorts) != 1 || len(got.Filters) != 4 {
		t.Fatalf("unexpected query: %+v", got)
	}
	want := map[string]string{
		searchfield.RequestID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		searchfield.RequestType: string(kind.RoleAssignmentChange),
		searchfield.Status:      string(kind.Pending),
		searchfield.CreatedAt:   "2026-01-01T06:30:00Z",
	}
	for _, filter := range got.Filters {
		if len(filter.Values) != 1 || filter.Values[0] != want[filter.Field] {
			t.Errorf("unexpected normalized filter: %+v", filter)
		}
	}
	if request.Filters[0].Values[0] != "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA" {
		t.Fatal("normalization mutated input")
	}
}

func TestApprovalSearchRejectsInvalidInput(t *testing.T) {
	validator := impl.New()
	filter := func(field, value string) coresearch.Request {
		return coresearch.Request{Filters: []coresearch.Filter{{Field: field, Operator: coresearch.OperatorEquals, Values: []string{value}}}}
	}
	for _, request := range []coresearch.Request{
		{SearchText: "\x00"},
		{SearchText: strings.Repeat("a", 10000)},
		{PageInfo: coresearch.PageRequest{RowSize: 10000}},
		{PageInfo: coresearch.PageRequest{Cursor: "invalid"}},
		{Sort: []coresearch.Sort{{Field: "untrusted", Direction: coresearch.DirectionAscending}}},
		filter("unknown", "value"),
		filter(searchfield.RequestID, "bad"),
		filter(searchfield.RequestID, "00000000-0000-0000-0000-000000000000"),
		filter(searchfield.RequestType, "UNKNOWN"),
		filter(searchfield.Status, "UNKNOWN"),
		filter(searchfield.CreatedAt, "invalid-date"),
	} {
		if _, err := validator.NormalizeSearch(request); err == nil {
			t.Errorf("invalid search accepted: %+v", request)
		}
	}
}
