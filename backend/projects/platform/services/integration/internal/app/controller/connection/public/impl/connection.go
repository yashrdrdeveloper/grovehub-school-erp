package impl

import (
	"context"
	"net/http"
	"strings"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
)

type Controller struct {
	service connectionservice.ConnectionService
}

var _ connectionpublic.ConnectionController = (*Controller)(nil)

func New(service connectionservice.ConnectionService) connectionpublic.ConnectionController {
	return &Controller{service: service}
}

func (c *Controller) FinishOAuth(writer http.ResponseWriter, request *http.Request) {
	controllerhelpers.RunStruct(writer, request, corepipeline.StructConfig[connectiondto.FinishOAuthRequest, connectiondto.OAuthCompletion]{
		Rules: coreannotation.ValidationRules[connectiondto.FinishOAuthRequest]{
			Normalize: func(input connectiondto.FinishOAuthRequest) (connectiondto.FinishOAuthRequest, error) {
				input.Params.Provider = strings.ToUpper(input.Params.Provider)
				return input, nil
			},
		},
		Service: func(ctx context.Context, input connectiondto.FinishOAuthRequest) (corepipeline.Result[connectiondto.OAuthCompletion], error) {
			result, err := c.service.FinishOAuth(ctx, input.Params.Provider, input.Query.Code, input.Query.State)
			if err != nil {
				return corepipeline.Result[connectiondto.OAuthCompletion]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}
