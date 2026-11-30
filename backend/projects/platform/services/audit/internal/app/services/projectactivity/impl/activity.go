package impl

import (
	"context"
	"errors"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	capability "grovehub/services/audit/internal/app/constants/capability"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
	validator "grovehub/services/audit/internal/app/validators/projectactivity"
)

type service struct { repo repository.Repository }

func New(repo repository.Repository) projectactivity.Service { return &service{repo:repo} }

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
	if !validator.ValidInput(input) { return coreerrors.NewError(definitions.ProjectActivityInvalid) }
	err = s.repo.Insert(ctx,entity.ProjectActivity{
		ProjectID:projectID, WorkloadID:execution.WorkloadID, EventID:input.EventID, ActorID:input.ActorID,
		ResourceID:input.ResourceID, Operation:input.Operation, OccurredAt:input.OccurredAt.UTC().Truncate(time.Microsecond), CorrelationID:input.CorrelationID,
	})
	if errors.Is(err,repository.ErrConflict) { return coreerrors.Wrap(definitions.ProjectActivityConflict,err) }
	if err != nil { return coreerrors.Wrap(definitions.ProjectActivityUnavailable,err) }
	return nil
}

func (s *service) Search(ctx context.Context,projectID string,input dto.SearchInput) (dto.SearchPage,error) {
	if _,err := authorize(ctx,projectID,capability.ProjectActivityRead); err != nil { return dto.SearchPage{},err }
	if !validator.ValidSearch(input) { return dto.SearchPage{},coreerrors.NewError(definitions.ProjectActivityInvalid) }
	values,err := s.repo.Search(ctx,projectID,input.RowSize+1,(input.PageNumber-1)*input.RowSize)
	if err != nil { return dto.SearchPage{},coreerrors.Wrap(definitions.ProjectActivityUnavailable,err) }
	for _,value := range values {
		if value.ProjectID != projectID { return dto.SearchPage{},coreerrors.NewError(definitions.ProjectActivityDenied) }
	}
	page := dto.SearchPage{Records:make([]dto.Response,0),PageNumber:input.PageNumber,RowSize:input.RowSize,HasMore:len(values)>input.RowSize}
	if page.HasMore { values = values[:input.RowSize] }
	for _,value := range values {
		page.Records = append(page.Records,dto.Response{ProjectID:value.ProjectID,WorkloadID:value.WorkloadID,Input:dto.Input{
			EventID:value.EventID,ActorID:value.ActorID,ResourceID:value.ResourceID,Operation:value.Operation,OccurredAt:value.OccurredAt,CorrelationID:value.CorrelationID,
		}})
	}
	return page,nil
}
