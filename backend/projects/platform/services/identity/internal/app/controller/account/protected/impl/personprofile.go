package impl

import (
	"context"

	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) PersonProfile(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControl, constants.NoStore)
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.GetRequest, dto.PersonProfile]{
		InvalidParams: definitions.InvalidRequest,
		Fallback:      definitions.Internal,
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.PersonProfile], error) {
			if utils.IsNull(controller.profile) {
				return corepipeline.Result[dto.PersonProfile]{}, helpers.Map(authorization.ErrUnavailable)
			}
			result, err := controller.profile.Execute(ctx, input.Params.AccountID)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
