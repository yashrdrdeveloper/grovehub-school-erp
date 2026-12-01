package impl

import (
	"context"
	"errors"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	capability "grovehub/services/audit/internal/app/constants/capability"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	mapper "grovehub/services/audit/internal/app/mappers/projectactivity"
	mapperimpl "grovehub/services/audit/internal/app/mappers/projectactivity/impl"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
	validator "grovehub/services/audit/internal/app/validators/projectactivity"
	validatorimpl "grovehub/services/audit/internal/app/validators/projectactivity/impl"
)

// @Service
type service struct {
	repo      repository.Repository
	validator validator.ProjectActivityValidator
	mapper    mapper.ProjectActivityMapper
}

var _ projectactivity.Service = (*service)(nil)

func New(repo repository.Repository) projectactivity.Service { return &service{repo: repo, validator: validatorimpl.New(), mapper: mapperimpl.NewProjectActivityMapper()} }

func authorize(ctx context.Context,projectID,permission string) (scope.Execution,error) {
	if ctx == nil || ctx.Err() != nil || utils.ValidateUUID(projectID) != nil {
		return scope.Execution{},coreerrors.NewError(definitions.ProjectActivityDenied)
	}
	execution,err := scope.Require(ctx,scope.Target{Level:scope.Project,ProjectID:projectID},permission)
	if err != nil || execution.PrincipalType != scope.Workload || utils.ValidateUUID(execution.WorkloadID) != nil || scope.ValidateExecution(execution) != nil {
		return scope.Execution{},coreerrors.NewError(definitions.ProjectActivityDenied)
	}
	return execution,nil
}

func (s *service) Write(ctx context.Context,projectID string,input dto.Input) error {
	execution,err := authorize(ctx,projectID,capability.ProjectActivityWrite)
	if err != nil { return err }
	if err := s.validator.WriteRules().Validate(input); err != nil { return err }
	err = s.repo.Insert(ctx, s.mapper.ToEntity(projectID, execution.WorkloadID, input))
	if errors.Is(err,repository.ErrConflict) { return coreerrors.Wrap(definitions.ProjectActivityConflict,err) }
	if err != nil { return coreerrors.Wrap(definitions.ProjectActivityUnavailable,err) }
	return nil
}

func (s *service) Search(ctx context.Context,projectID string,input dto.SearchInput) (dto.SearchPage,error) {
	if _,err := authorize(ctx,projectID,capability.ProjectActivityRead); err != nil { return dto.SearchPage{},err }
	if err := s.validator.SearchRules().Validate(input); err != nil { return dto.SearchPage{}, err }
	values,err := s.repo.Search(ctx,projectID,input.RowSize+1,(input.PageNumber-1)*input.RowSize)
	if err != nil { return dto.SearchPage{},coreerrors.Wrap(definitions.ProjectActivityUnavailable,err) }
	for _,value := range values {
		if value.ProjectID != projectID { return dto.SearchPage{},coreerrors.NewError(definitions.ProjectActivityDenied) }
	}
	page := dto.SearchPage{Records:make([]dto.Response,0),PageNumber:input.PageNumber,RowSize:input.RowSize,HasMore:len(values)>input.RowSize}
	if page.HasMore { values = values[:input.RowSize] }
	for _,value := range values {
		page.Records = append(page.Records, s.mapper.ToResponse(value))
	}
	return page,nil
}
