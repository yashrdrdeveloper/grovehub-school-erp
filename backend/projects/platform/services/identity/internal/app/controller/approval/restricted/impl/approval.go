package impl

import (
	"context"
	"net/http"

	headercontext "grovehub/libs/core/headercontext"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/controller/approval/restricted"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) Approve(writer http.ResponseWriter, request *http.Request) {
	controller.decide(writer, request, kind.Approve)
}

func (controller *Controller) decide(writer http.ResponseWriter, request *http.Request, decision kind.Decision) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.DecisionRequest, dto.Summary](func(ctx context.Context, input dto.DecisionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.mutations.Decide(ctx, dto.Review{RequestID: input.Params.RequestID, Version: input.RequestBody.Version, Decision: decision, Comment: input.RequestBody.Comment})
		if err != nil {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(err)
		}
		return corepipeline.OK(controller.mapper.ToSummary(result)), nil
	}))
}

func (controller *Controller) Cancel(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.VersionRequest, dto.Summary](func(ctx context.Context, input dto.VersionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.mutations.Cancel(ctx, input.Params.RequestID, input.RequestBody.Version)
		if err != nil {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(err)
		}
		return corepipeline.OK(controller.mapper.ToSummary(result)), nil
	}))
}

type Controller struct {
	service   approval.Reader
	mutations approval.Service
	executor  approval.Executor
	mapper    approvalmapper.Mapper
}

var _ restricted.ApprovalController = (*Controller)(nil)

// Missing mutation/execution dependencies deny their respective operations.
// Production composition supplies all three; isolated read fixtures may not.
func New(service approval.Reader, mutations approval.Service, executor approval.Executor, mapper approvalmapper.Mapper) restricted.ApprovalController {
	return &Controller{service: service, mutations: mutations, executor: executor, mapper: mapper}
}

func (controller *Controller) Detail(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Detail](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.Detail(ctx, input.Params.RequestID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Execute(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.VersionRequest, dto.Summary](func(ctx context.Context, input dto.VersionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.executor) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.executor.Execute(ctx, input.Params.RequestID, input.RequestBody.Version)
		if err != nil {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(err)
		}
		return corepipeline.OK(controller.mapper.ToSummary(result)), nil
	}))
}

func (controller *Controller) History(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.SearchRequest, coresearch.Result[dto.Summary]](func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[coresearch.Result[dto.Summary]], error) {
		result, err := controller.service.History(ctx, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Inbox(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.SearchRequest, coresearch.Result[dto.Summary]](func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[coresearch.Result[dto.Summary]], error) {
		result, err := controller.service.Inbox(ctx, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) PendingCount(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.CountRequest, dto.Count](func(ctx context.Context, input dto.CountRequest) (corepipeline.Result[dto.Count], error) {
		result, err := controller.service.PendingCount(ctx)
		return corepipeline.OK(dto.Count{Pending: result}), helpers.Map(err)
	}))
}

func (controller *Controller) Reject(writer http.ResponseWriter, request *http.Request) {
	controller.decide(writer, request, kind.Reject)
}

func (controller *Controller) SubmitAssignment(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.AssignmentRequest, dto.Summary](func(ctx context.Context, input dto.AssignmentRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		input.RequestBody.IdempotencyKey = headercontext.IdempotencyKey(ctx)
		result, err := controller.mutations.CreateAssignment(ctx, input.RequestBody)
		if err != nil {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(err)
		}
		return corepipeline.Created(controller.mapper.ToSummary(result)), nil
	}))
}

func (controller *Controller) SubmitLifecycle(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.LifecycleRequest, dto.Summary](func(ctx context.Context, input dto.LifecycleRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		input.RequestBody.IdempotencyKey = headercontext.IdempotencyKey(ctx)
		result, err := controller.mutations.CreateLifecycle(ctx, input.RequestBody)
		if err != nil {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(err)
		}
		return corepipeline.Created(controller.mapper.ToSummary(result)), nil
	}))
}

func (controller *Controller) SubmitPermissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.PermissionRequest, dto.Summary](func(ctx context.Context, input dto.PermissionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		input.RequestBody.IdempotencyKey = headercontext.IdempotencyKey(ctx)
		result, err := controller.mutations.CreatePermissions(ctx, input.RequestBody)
		if err != nil {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(err)
		}
		return corepipeline.Created(controller.mapper.ToSummary(result)), nil
	}))
}
