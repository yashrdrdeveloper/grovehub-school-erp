package role_test

import (
	"testing"
	"time"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domain "grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/entity"
	mapperimpl "grovehub/services/identity/internal/app/mappers/role/impl"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
)

func TestRoleDetailProjectionCopiesPersonasAndPreservesEmptySlice(t *testing.T) {
	created := time.Date(2026, 11, 12, 13, 14, 15, 0, time.UTC)
	input := rolerepo.Detail{
		Role:     entity.Role{RoleID: "role-1", TenantID: "tenant-private", Name: "Teacher", Description: "school role", Status: domain.RoleActive, Version: 6, CreatedAt: created, UpdatedAt: created},
		Personas: []authconstants.PersonaCode{"TEACHER", "STAFF"},
	}
	got := mapperimpl.New().ToDetail(input)
	if got.RoleID != input.Role.RoleID || got.Name != input.Role.Name || got.Status != string(input.Role.Status) || got.Version != input.Role.Version || len(got.Personas) != 2 {
		t.Fatalf("role detail projection mismatch: %#v", got)
	}
	got.Personas[0] = "CHANGED"
	if input.Personas[0] != "TEACHER" {
		t.Fatal("role response shares persona storage with repository result")
	}
	empty := mapperimpl.New().ToDetail(rolerepo.Detail{}).Personas
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty personas must remain a non-nil empty list: %#v", empty)
	}
}
