package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	profile "grovehub/services/identity/internal/app/services/account/operations/personprofile"
	"grovehub/services/identity/internal/app/services/authorization"
	"net/http"
)

func (controller *Controller) PersonProfile(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.GetRequest, dto.PersonProfile]{
		InvalidParams: definitions.InvalidRequest,
		Fallback:      definitions.Internal,
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.PersonProfile], error) {
			if controller.profile == nil {
				return corepipeline.Result[dto.PersonProfile]{}, helpers.Map(authorization.ErrUnavailable)
			}
			result, err := controller.profile.Execute(ctx, input.Params.AccountID)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
