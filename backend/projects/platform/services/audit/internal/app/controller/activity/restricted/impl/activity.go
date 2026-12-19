package impl

import (
	"context"
	"net/http"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/controller/activity/restricted"
	"grovehub/services/audit/internal/app/controller/activity/restricted/constants"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/services/activity"
)

type Controller struct{ service activity.Service }

var _ restricted.ActivityController = (*Controller)(nil)

func New(service activity.Service) restricted.ActivityController {
	return &Controller{service: service}
}

func (controller *Controller) Search(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControlHeader, constants.NoStore)
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.SearchRequest, dto.Page]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		StrictQuery:        true,
		InvalidQuery:       definitions.InvalidRequest,
		MaxBodyBytes:       constants.MaxActivitySearchBodyBytes,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[dto.Page], error) {
			result, err := controller.service.Search(ctx, input.RequestBody)
			return corepipeline.OK(result), err
		},
	})
}
