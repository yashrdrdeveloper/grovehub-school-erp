package projectactivity_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
	activitymapper "grovehub/services/audit/internal/app/mappers/projectactivity/impl"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity/impl"
	activityvalidator "grovehub/services/audit/internal/app/validators/projectactivity/impl"
)

const projectID = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
const otherProject = "e93696cc-15f0-4e06-9577-0d5cfc2a83c9"
const workloadID = "e93696cc-15f0-4e06-9577-0d5cfc2a83ca"
const eventID = "e93696cc-15f0-4e06-9577-0d5cfc2a83cb"

type fakeRepository struct {
	value   entity.ProjectActivity
	records []entity.ProjectActivity
	err     error
	calls   int
}

func (r *fakeRepository) Insert(_ context.Context, value entity.ProjectActivity) error {
	r.calls++
	r.value = value
	return r.err
}
func (r *fakeRepository) Search(_ context.Context, _ string, _, _ int) ([]entity.ProjectActivity, error) {
	r.calls++
	return r.records, r.err
}
func execution(t *testing.T, permission string, target scope.Target) context.Context {
	t.Helper()
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target: target, Capability: permission, PrincipalType: scope.Workload, PrincipalID: workloadID, WorkloadID: workloadID,
	})
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}
func status(t *testing.T, err error, expected int) {
	t.Helper()
	var app *coreerrors.Error
	if !errors.As(err, &app) || app.Definition().HTTPStatus() != expected {
		t.Fatalf("expected %d, got %v", expected, err)
	}
}

func TestProjectActivityService(t *testing.T) {
	target := scope.Target{Level: scope.Project, ProjectID: projectID}
	write := execution(t, capability.ProjectActivityWrite, target)
	read := execution(t, capability.ProjectActivityRead, target)
	repo := &fakeRepository{}
	svc := impl.New(repo, activityvalidator.New(), activitymapper.NewProjectActivityMapper())
	input := dto.Input{EventID: eventID, ActorID: workloadID, ResourceID: eventID, Operation: "RESOURCE_UPDATED", OccurredAt: time.Now()}
	if err := svc.Write(write, projectID, input); err != nil {
		t.Fatal(err)
	}
	if repo.value.ProjectID != projectID || repo.value.WorkloadID != workloadID || repo.value.EventID != eventID {
		t.Fatal(repo.value)
	}
	calls := repo.calls
	status(t, svc.Write(write, otherProject, input), http.StatusForbidden)
	status(t, svc.Write(read, projectID, input), http.StatusForbidden)
	status(t, svc.Write(context.Background(), projectID, input), http.StatusForbidden)
	tenant := execution(t, capability.ProjectActivityWrite, scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: otherProject})
	status(t, svc.Write(tenant, projectID, input), http.StatusForbidden)
	invalid := input
	invalid.Operation = "invalid operation"
	status(t, svc.Write(write, projectID, invalid), http.StatusBadRequest)
	if repo.calls != calls {
		t.Fatal("invalid write reached storage")
	}
	repo.err = repository.ErrConflict
	status(t, svc.Write(write, projectID, input), http.StatusConflict)
	repo.err = errors.New("storage unavailable")
	status(t, svc.Write(write, projectID, input), http.StatusServiceUnavailable)
	repo.err = nil
	repo.records = []entity.ProjectActivity{repo.value, repo.value}
	page, err := svc.Search(read, projectID, dto.SearchInput{PageNumber: 1, RowSize: 1})
	if err != nil || !page.HasMore || len(page.Records) != 1 || page.Records[0].WorkloadID != workloadID {
		t.Fatal(page, err)
	}
	repo.records[1].ProjectID = otherProject
	_, err = svc.Search(read, projectID, dto.SearchInput{PageNumber: 1, RowSize: 1})
	status(t, err, http.StatusForbidden)
	_, err = svc.Search(read, projectID, dto.SearchInput{PageNumber: 1, RowSize: 101})
	status(t, err, http.StatusBadRequest)
	_, err = svc.Search(write, projectID, dto.SearchInput{PageNumber: 1, RowSize: 1})
	status(t, err, http.StatusForbidden)
}
