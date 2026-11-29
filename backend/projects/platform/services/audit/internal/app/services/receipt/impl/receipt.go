package impl

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/audit/internal/app/constants/receipt"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	repository "grovehub/services/audit/internal/app/repository/receipt"
	"grovehub/services/audit/internal/app/services/receipt"
)

var (
	invalid = coreerrors.NewDefinition("AUDIT_RECEIPT_INVALID", "Invalid receipt", http.StatusBadRequest)
	denied = coreerrors.NewDefinition("AUDIT_RECEIPT_DENIED", "Access denied", http.StatusForbidden)
	conflict = coreerrors.NewDefinition("AUDIT_RECEIPT_CONFLICT", "Receipt conflict", http.StatusConflict)
	notFound = coreerrors.NewDefinition("AUDIT_RECEIPT_NOT_FOUND", "Receipt not found", http.StatusNotFound)
	unavailable = coreerrors.NewDefinition("AUDIT_RECEIPT_UNAVAILABLE", "Receipt storage unavailable", http.StatusServiceUnavailable)
)

type service struct {
	repo repository.Repository
}

func New(repo repository.Repository) receipt.Service {
	return &service{repo: repo}
}

func authorize(ctx context.Context, target scope.Target, capability string) (scope.Execution, error) {
	execution, err := scope.Require(ctx, target, capability)
	if ctx == nil || ctx.Err() != nil || err != nil || target.Level != scope.Tenant ||
		execution.PrincipalType != scope.Workload || scope.ValidateExecution(execution) != nil ||
		utils.ValidateUUID(target.ProjectID) != nil || utils.ValidateUUID(target.TenantID) != nil ||
		utils.ValidateUUID(execution.WorkloadID) != nil {
		return scope.Execution{}, coreerrors.NewError(denied)
	}
	return execution, nil
}

func validText(value string, max int) bool {
	return value != "" && len(value) <= max && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "\x00\r\n\t")
}

func (s *service) Write(ctx context.Context, target scope.Target, input dto.Input) error {
	execution, err := authorize(ctx, target, capability.WriteCapability)
	if err != nil {
		return err
	}
	if utils.ValidateUUID(input.ExecutionID) != nil || !validText(input.ResourceType, 128) ||
		!validText(input.ResourceID, 256) || !validText(input.Operation, 128) ||
		input.PreviousVersion < 0 || input.OccurredAt.IsZero() ||
		(input.CorrelationID != nil && utils.ValidateUUID(*input.CorrelationID) != nil) {
		return coreerrors.NewError(invalid)
	}
	err = s.repo.Insert(ctx, entity.MutationReceipt{
		ProjectID: target.ProjectID, TenantID: target.TenantID,
		ExecutionID: input.ExecutionID, WorkloadID: execution.WorkloadID,
		ResourceType: input.ResourceType, ResourceID: input.ResourceID,
		Operation: input.Operation, PreviousVersion: input.PreviousVersion,
		CorrelationID: input.CorrelationID, OccurredAt: input.OccurredAt.UTC().Truncate(time.Microsecond),
	})
	if errors.Is(err, repository.ErrConflict) {
		return coreerrors.NewError(conflict)
	}
	if err != nil {
		return coreerrors.Wrap(unavailable, err)
	}
	return nil
}

func (s *service) Get(ctx context.Context, target scope.Target, executionID string) (dto.Response, error) {
	if _, err := authorize(ctx, target, capability.ReadCapability); err != nil {
		return dto.Response{}, err
	}
	if utils.ValidateUUID(executionID) != nil {
		return dto.Response{}, coreerrors.NewError(invalid)
	}
	value, err := s.repo.Get(ctx, target, executionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.Response{}, coreerrors.NewError(notFound)
	}
	if err != nil {
		return dto.Response{}, coreerrors.Wrap(unavailable, err)
	}
	if value.ProjectID != target.ProjectID || value.TenantID != target.TenantID || value.ExecutionID != executionID {
		return dto.Response{}, coreerrors.NewError(denied)
	}
	return response(value), nil
}

func response(value entity.MutationReceipt) dto.Response {
	return dto.Response{
		ProjectID: value.ProjectID, TenantID: value.TenantID, WorkloadID: value.WorkloadID,
		ExecutionID: value.ExecutionID, ResourceType: value.ResourceType,
		ResourceID: value.ResourceID, Operation: value.Operation, PreviousVersion: strconv.FormatInt(value.PreviousVersion, 10),
		CorrelationID: value.CorrelationID, OccurredAt: value.OccurredAt,
	}
}

func (s *service) Search(ctx context.Context, target scope.Target, input dto.SearchInput) (dto.SearchPage, error) {
	if _, err := authorize(ctx, target, capability.ReadCapability); err != nil {
		return dto.SearchPage{}, err
	}
	if input.PageNumber < 1 || input.PageNumber > 10000 || input.RowSize < 1 || input.RowSize > 100 ||
		(input.ResourceType != "" && !validText(input.ResourceType, 128)) ||
		(input.ResourceID != "" && !validText(input.ResourceID, 256)) ||
		(input.Operation != "" && !validText(input.Operation, 128)) {
		return dto.SearchPage{}, coreerrors.NewError(invalid)
	}

	values, err := s.repo.Search(ctx, target, input)
	if err != nil {
		return dto.SearchPage{}, coreerrors.Wrap(unavailable, err)
	}
	// Reject an ownership mismatch even on the lookahead row.
	for _, value := range values {
		if value.ProjectID != target.ProjectID || value.TenantID != target.TenantID {
			return dto.SearchPage{}, coreerrors.NewError(denied)
		}
	}
	page := dto.SearchPage{
		Records: make([]dto.Response, 0), PageNumber: input.PageNumber, RowSize: input.RowSize,
		HasMore: len(values) > input.RowSize,
	}
	if page.HasMore {
		values = values[:input.RowSize]
	}
	for _, value := range values {
		page.Records = append(page.Records, response(value))
	}
	return page, nil
}
