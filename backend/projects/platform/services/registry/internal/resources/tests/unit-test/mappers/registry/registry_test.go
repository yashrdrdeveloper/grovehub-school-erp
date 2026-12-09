package registry_test

import (
	"encoding/json"
	"testing"
	"time"

	domain "grovehub/services/registry/internal/app/constants/domain"
	projectdto "grovehub/services/registry/internal/app/dto/project"
	tenantdto "grovehub/services/registry/internal/app/dto/tenant"
	workloaddto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	projectmapper "grovehub/services/registry/internal/app/mappers/project/impl"
	tenantmapper "grovehub/services/registry/internal/app/mappers/tenant/impl"
	workloadmapper "grovehub/services/registry/internal/app/mappers/workload/impl"
)

func TestProjectProjectionMatchesExistingResponse(t *testing.T) {
	created := time.Date(2026, 2, 3, 4, 5, 6, 123456789, time.FixedZone("offset", 5*60*60+30*60))
	value := entity.Project{ProjectID: "project-1", Code: "school", Name: "School", Status: domain.Active, Version: 7, CreatedAt: created, UpdatedAt: created.Add(time.Second)}
	got := projectmapper.NewProjectMapper().ToResponse(value)
	want := projectdto.Response{ProjectID: value.ProjectID, Code: value.Code, Name: value.Name, Status: value.Status, Version: value.Version, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt}
	if got != want {
		t.Fatalf("project response mismatch: got %#v, want %#v", got, want)
	}
	assertJSON(t, got, `{"projectId":"project-1","code":"school","name":"School","status":"ACTIVE","version":7,"createdAt":"2026-02-03T04:05:06.123456789+05:30","updatedAt":"2026-02-03T04:05:07.123456789+05:30"}`)
}

func TestTenantProjectionMatchesExistingResponse(t *testing.T) {
	created := time.Date(2026, 3, 4, 5, 6, 7, 890000000, time.UTC)
	value := entity.Tenant{TenantID: "tenant-1", ProjectID: "project-1", ExternalReference: "ext-1", SessionGeneration: 9, Status: domain.Disabled, Version: 4, CreatedAt: created, UpdatedAt: created}
	got := tenantmapper.NewTenantMapper().ToResponse(value)
	want := tenantdto.Response{ProjectID: value.ProjectID, TenantID: value.TenantID, ExternalReference: value.ExternalReference, SessionGeneration: value.SessionGeneration, Status: value.Status, Version: value.Version, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt}
	if got != want {
		t.Fatalf("tenant response mismatch: got %#v, want %#v", got, want)
	}
	assertJSON(t, got, `{"projectId":"project-1","tenantId":"tenant-1","externalReference":"ext-1","sessionGeneration":9,"status":"DISABLED","version":4,"createdAt":"2026-03-04T05:06:07.89Z","updatedAt":"2026-03-04T05:06:07.89Z"}`)
}

func TestWorkloadProjectionPreservesOptionalProjectID(t *testing.T) {
	created := time.Date(2026, 4, 5, 6, 7, 8, 0, time.UTC)
	mapper := workloadmapper.NewWorkloadMapper()
	value := entity.Workload{WorkloadID: "workload-1", Subject: "sub", Issuer: "issuer", Status: domain.Active, Version: 2, CreatedAt: created, UpdatedAt: created}
	got := mapper.ToResponse(value)
	want := workloaddto.Response{WorkloadID: value.WorkloadID, Subject: value.Subject, Issuer: value.Issuer, Status: value.Status, Version: value.Version, CreatedAt: created, UpdatedAt: created}
	if got != want {
		t.Fatalf("workload response mismatch: got %#v, want %#v", got, want)
	}
	assertJSON(t, got, `{"workloadId":"workload-1","subject":"sub","issuer":"issuer","status":"ACTIVE","version":2,"createdAt":"2026-04-05T06:07:08Z","updatedAt":"2026-04-05T06:07:08Z"}`)

	projectID := "project-2"
	value.ProjectID = &projectID
	got = mapper.ToResponse(value)
	want.ProjectID = &projectID
	if got != want || got.ProjectID != &projectID {
		t.Fatalf("workload optional project ID semantics changed: got %#v", got)
	}
	assertJSON(t, got, `{"workloadId":"workload-1","projectId":"project-2","subject":"sub","issuer":"issuer","status":"ACTIVE","version":2,"createdAt":"2026-04-05T06:07:08Z","updatedAt":"2026-04-05T06:07:08Z"}`)
}

func assertJSON(t *testing.T, value any, expected string) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != expected {
		t.Fatalf("JSON mismatch:\n got: %s\nwant: %s", encoded, expected)
	}
}
