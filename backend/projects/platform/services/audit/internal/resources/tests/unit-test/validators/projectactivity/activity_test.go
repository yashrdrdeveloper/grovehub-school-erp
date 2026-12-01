package projectactivity_test

import (
	"strings"
	"testing"
	"time"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/validators/projectactivity/impl"
)

func TestProjectActivityInput(t *testing.T) {
	const id = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
	correlation := id
	invalid := "invalid"
	valid := dto.Input{
		EventID: id, ActorID: id, ResourceID: id,
		Operation: "RESOURCE_UPDATED", OccurredAt: time.Now().UTC(),
		CorrelationID: &correlation,
	}
	for _, test := range []struct {
		name string
		edit func(*dto.Input)
		want bool
	}{
		{"valid", func(*dto.Input) {}, true},
		{"optional correlation", func(v *dto.Input) { v.CorrelationID = nil }, true},
		{"bad event", func(v *dto.Input) { v.EventID = invalid }, false},
		{"bad actor", func(v *dto.Input) { v.ActorID = invalid }, false},
		{"bad resource", func(v *dto.Input) { v.ResourceID = invalid }, false},
		{"bad correlation", func(v *dto.Input) { v.CorrelationID = &invalid }, false},
		{"empty operation", func(v *dto.Input) { v.Operation = "" }, false},
		{"lowercase operation", func(v *dto.Input) { v.Operation = "updated" }, false},
		{"operation too long", func(v *dto.Input) { v.Operation = strings.Repeat("A", 129) }, false},
		{"max operation length", func(v *dto.Input) { v.Operation = strings.Repeat("A", 128) }, true},
		{"operation separators", func(v *dto.Input) { v.Operation = "A.B_C-D1" }, true},
		{"zero time", func(v *dto.Input) { v.OccurredAt = time.Time{} }, false},
		{"future time", func(v *dto.Input) { v.OccurredAt = time.Now().Add(time.Hour) }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := valid
			test.edit(&input)
			if got := impl.New().WriteRules().Validate(input) == nil; got != test.want {
				t.Fatalf("expected %t, got %t", test.want, got)
			}
		})
	}
}

func TestProjectActivitySearchBounds(t *testing.T) {
	for _, test := range []struct {
		page, size int
		want       bool
	}{
		{1, 1, true}, {10000, 100, true},
		{0, 1, false}, {-1, 1, false}, {10001, 1, false},
		{1, 0, false}, {1, -1, false}, {1, 101, false},
	} {
		if got := impl.New().SearchRules().Validate(dto.SearchInput{PageNumber: test.page, RowSize: test.size}) == nil; got != test.want {
			t.Fatalf("page %d size %d: expected %t, got %t", test.page, test.size, test.want, got)
		}
	}
}
