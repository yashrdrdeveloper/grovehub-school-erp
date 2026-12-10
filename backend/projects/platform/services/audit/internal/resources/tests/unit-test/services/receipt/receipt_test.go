package receipt_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	receiptmapper "grovehub/services/audit/internal/app/mappers/receipt/impl"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt/impl"
	receiptvalidator "grovehub/services/audit/internal/app/validators/receipt/impl"
)

const (
	projectID   = "018e1234-1234-7123-8123-123456789abc"
	tenantID    = "018e1234-1234-7123-8123-123456789abd"
	executionID = "018e1234-1234-7123-8123-123456789abe"
	workloadID  = "018e1234-1234-7123-8123-123456789abf"
)

type repo struct {
	value entity.MutationReceipt
	calls int
	err   error
}

func (r *repo) Insert(_ context.Context, value entity.MutationReceipt) error {
	r.calls++
	r.value = value
	return r.err
}

func (r *repo) Get(_ context.Context, target scope.Target, id string) (entity.MutationReceipt, error) {
	r.calls++
	return r.value, r.err
}

func (r *repo) Search(_ context.Context, _ scope.Target, _ dto.SearchInput) ([]entity.MutationReceipt, error) {
	r.calls++
	return []entity.MutationReceipt{r.value}, r.err
}

func verified(t *testing.T, target scope.Target, capability string) context.Context {
	t.Helper()
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target: target, Capability: capability, PrincipalType: scope.Workload,
		PrincipalID: workloadID, WorkloadID: workloadID,
	})
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}

func expectStatus(t *testing.T, err error, status int) {
	t.Helper()
	var app *coreerrors.Error
	if !errors.As(err, &app) || app.Definition().HTTPStatus() != status {
		t.Fatalf("expected status %d, got %v", status, err)
	}
}

func TestScopedReceiptWriteAndRead(t *testing.T) {
	target := scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
	r := &repo{}
	service := impl.New(r, receiptvalidator.New(), receiptmapper.NewReceiptMapper())
	input := dto.Input{
		ExecutionID: executionID, ResourceType: "configuration", ResourceID: "resource-1",
		Operation: "UPDATE", PreviousVersion: 2, OccurredAt: time.Now(),
	}
	if err := service.Write(verified(t, target, capability.ReceiptWrite), target, input); err != nil {
		t.Fatal(err)
	}
	if r.value.ProjectID != projectID || r.value.TenantID != tenantID || r.value.WorkloadID != workloadID {
		t.Fatalf("receipt ownership not derived from execution: %+v", r.value)
	}
	result, err := service.Get(verified(t, target, capability.ReceiptRead), target, executionID)
	if err != nil || result.ExecutionID != executionID || result.ResourceType != "configuration" {
		t.Fatalf("unexpected receipt: %+v, %v", result, err)
	}

	calls := r.calls
	other := target
	other.ProjectID = "018e1234-1234-7123-8123-123456789ab0"
	expectStatus(t, service.Write(verified(t, target, capability.ReceiptWrite), other, input), http.StatusForbidden)
	expectStatus(t, service.Write(context.Background(), target, input), http.StatusForbidden)
	expectStatus(t, service.Write(verified(t, target, capability.ReceiptRead), target, input), http.StatusForbidden)
	if r.calls != calls {
		t.Fatal("unauthorized write reached storage")
	}
	_, err = service.Get(verified(t, other, capability.ReceiptRead), other, executionID)
	expectStatus(t, err, http.StatusForbidden)
	r.err = repository.ErrConflict
	expectStatus(t, service.Write(verified(t, target, capability.ReceiptWrite), target, input), http.StatusConflict)
	r.err = errors.New("unavailable")
	expectStatus(t, service.Write(verified(t, target, capability.ReceiptWrite), target, input), http.StatusServiceUnavailable)
	input.PreviousVersion = -1
	expectStatus(t, service.Write(verified(t, target, capability.ReceiptWrite), target, input), http.StatusBadRequest)
}

func TestScopedReceiptSearch(t *testing.T) {
	target := scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
	r := &repo{value: entity.MutationReceipt{ProjectID: projectID, TenantID: tenantID, ExecutionID: executionID}}
	service := impl.New(r, receiptvalidator.New(), receiptmapper.NewReceiptMapper())
	ctx := verified(t, target, capability.ReceiptRead)
	input := dto.SearchInput{PageNumber: 1, RowSize: 10}
	page, err := service.Search(ctx, target, input)
	if err != nil || len(page.Records) != 1 || page.HasMore {
		t.Fatalf("unexpected receipt page %+v, %v", page, err)
	}
	_, err = service.Search(ctx, target, dto.SearchInput{PageNumber: 1, RowSize: 101})
	expectStatus(t, err, http.StatusBadRequest)
	r.value.TenantID = "wrong"
	_, err = service.Search(ctx, target, input)
	expectStatus(t, err, http.StatusForbidden)
}
