package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/audit/internal/app/constants/capability"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	definitions "grovehub/services/audit/internal/app/constants/error"
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	mapperimpl "grovehub/services/audit/internal/app/mappers/receipt/impl"
	repository "grovehub/services/audit/internal/app/repository/receipt"
	"grovehub/services/audit/internal/app/services/receipt"
	validator "grovehub/services/audit/internal/app/validators/receipt"
	validatorimpl "grovehub/services/audit/internal/app/validators/receipt/impl"
)

// @Service
type service struct {
	repo      repository.Repository
	validator validator.ReceiptValidator
	mapper    mapper.ReceiptMapper
}

var _ receipt.Service = (*service)(nil)

func New(repo repository.Repository) receipt.Service {
	return &service{repo: repo, validator: validatorimpl.New(), mapper: mapperimpl.NewReceiptMapper()}
}

func authorize(ctx context.Context, target scope.Target, capability string) (scope.Execution, error) {
	execution, err := scope.Require(ctx, target, capability)
	if ctx == nil || ctx.Err() != nil || err != nil || target.Level != scope.Tenant ||
		execution.PrincipalType != scope.Workload || scope.ValidateExecution(execution) != nil ||
		utils.IsInvalidUUID(target.ProjectID) || utils.IsInvalidUUID(target.TenantID) ||
		utils.IsInvalidUUID(execution.WorkloadID) {
		return scope.Execution{}, coreerrors.NewError(definitions.ReceiptDenied)
	}
	return execution, nil
}

func (s *service) Write(ctx context.Context, target scope.Target, input dto.Input) error {
	execution, err := authorize(ctx, target, capability.ReceiptWrite)
	if err != nil {
		return err
	}
	if err := s.validator.WriteRules().Validate(input); err != nil {
		return err
	}
	err = s.repo.Insert(ctx, s.mapper.ToEntity(target, execution.WorkloadID, input))
	if errors.Is(err, repository.ErrConflict) {
		return coreerrors.NewError(definitions.ReceiptConflict)
	}
	if err != nil {
		return coreerrors.Wrap(definitions.ReceiptUnavailable, err)
	}
	return nil
}

func (s *service) Get(ctx context.Context, target scope.Target, executionID string) (dto.Response, error) {
	if _, err := authorize(ctx, target, capability.ReceiptRead); err != nil {
		return dto.Response{}, err
	}
	if err := s.validator.GetRules().Validate(dto.GetParams{ExecutionID: executionID}); err != nil {
		return dto.Response{}, err
	}
	value, err := s.repo.Get(ctx, target, executionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.Response{}, coreerrors.NewError(definitions.ReceiptNotFound)
	}
	if err != nil {
		return dto.Response{}, coreerrors.Wrap(definitions.ReceiptUnavailable, err)
	}
	if value.ProjectID != target.ProjectID || value.TenantID != target.TenantID || value.ExecutionID != executionID {
		return dto.Response{}, coreerrors.NewError(definitions.ReceiptDenied)
	}
	return s.mapper.ToResponse(value), nil
}

func (s *service) Search(ctx context.Context, target scope.Target, input dto.SearchInput) (dto.SearchPage, error) {
	if _, err := authorize(ctx, target, capability.ReceiptRead); err != nil {
		return dto.SearchPage{}, err
	}
	if err := s.validator.SearchRules().Validate(input); err != nil {
		return dto.SearchPage{}, err
	}

	values, err := s.repo.Search(ctx, target, input)
	if err != nil {
		return dto.SearchPage{}, coreerrors.Wrap(definitions.ReceiptUnavailable, err)
	}
	// Reject an ownership mismatch even on the lookahead row.
	for _, value := range values {
		if value.ProjectID != target.ProjectID || value.TenantID != target.TenantID {
			return dto.SearchPage{}, coreerrors.NewError(definitions.ReceiptDenied)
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
		page.Records = append(page.Records, s.mapper.ToResponse(value))
	}
	return page, nil
}
