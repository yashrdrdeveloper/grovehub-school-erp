package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
)

func (controller *Controller) transition(writer http.ResponseWriter, request *http.Request, action string) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Account](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Account], error) {
		result, err := controller.service.Transition(ctx, input.Params.AccountID, action)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Suspend(writer http.ResponseWriter, request *http.Request) {
	controller.transition(writer, request, "suspend")
}

func (controller *Controller) Activate(writer http.ResponseWriter, request *http.Request) {
	controller.transition(writer, request, "activate")
}

func (controller *Controller) Deactivate(writer http.ResponseWriter, request *http.Request) {
	controller.transition(writer, request, "deactivate")
}
