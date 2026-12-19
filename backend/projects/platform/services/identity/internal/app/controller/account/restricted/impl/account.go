package impl

import (
	"context"
	"net/http"

	headercontext "grovehub/libs/core/headercontext"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	protected "grovehub/services/identity/internal/app/controller/account/restricted"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account"
	personprofile "grovehub/services/identity/internal/app/services/account/operations/personprofile"
	roles "grovehub/services/identity/internal/app/services/account/operations/roles"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) Activate(writer http.ResponseWriter, request *http.Request) {
	controller.transition(writer, request, constants.AccountActivateAction)
}

type Controller struct {
	service account.Service
	catalog roles.Operation
	profile personprofile.Operation
}

var _ protected.AccountController = (*Controller)(nil)

func New(service account.Service, catalog roles.Operation, profile personprofile.Operation) protected.AccountController {
	return &Controller{service: service, catalog: catalog, profile: profile}
}

func (controller *Controller) Create(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.CreateRequest, dto.CreateResult](func(ctx context.Context, input dto.CreateRequest) (corepipeline.Result[dto.CreateResult], error) {
		result, err := controller.service.Create(ctx, input.RequestBody, headercontext.IdempotencyKey(ctx))
		return corepipeline.Created(result), helpers.Map(err)
	}))
}

func (controller *Controller) Deactivate(writer http.ResponseWriter, request *http.Request) {
	controller.transition(writer, request, constants.AccountDeactivateAction)
}

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Account](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Account], error) {
		result, err := controller.service.Get(ctx, input.Params.AccountID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) transition(writer http.ResponseWriter, request *http.Request, action string) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Account](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Account], error) {
		result, err := controller.service.Transition(ctx, input.Params.AccountID, action)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) PersonProfile(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControl, constants.NoStore)
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.PersonProfile](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.PersonProfile], error) {
		if utils.IsNull(controller.profile) {
			return corepipeline.Result[dto.PersonProfile]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.profile.Execute(ctx, input.Params.AccountID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Resend(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.ResendResult](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.ResendResult], error) {
		err := controller.service.Resend(ctx, input.Params.AccountID)
		return corepipeline.Result[dto.ResendResult]{
			StatusCode: http.StatusAccepted,
			Data: dto.ResendResult{
				AccountID:        input.Params.AccountID,
				InvitationStatus: constants.InvitationQueued,
			},
		}, helpers.Map(err)
	}))
}

func (controller *Controller) Roles(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.RolesRequest, []dto.Role](func(ctx context.Context, input dto.RolesRequest) (corepipeline.Result[[]dto.Role], error) {
		if utils.IsNull(controller.catalog) {
			return corepipeline.Result[[]dto.Role]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.catalog.Execute(ctx)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Search(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.SearchRequest, coresearch.Result[dto.Account]](func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[coresearch.Result[dto.Account]], error) {
		result, err := controller.service.Search(ctx, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Suspend(writer http.ResponseWriter, request *http.Request) {
	controller.transition(writer, request, constants.AccountSuspendAction)
}

func (controller *Controller) Update(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.UpdateRequest, dto.Account](func(ctx context.Context, input dto.UpdateRequest) (corepipeline.Result[dto.Account], error) {
		result, err := controller.service.Update(ctx, input.Params.AccountID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
