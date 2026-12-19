package impl

import (
	"context"
	"net/http"

	controller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/authentication/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/authentication/restricted/constants"
	identityservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/authentication"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	identityauth "grovehub/services/identity/client/authentication/dto"
)

type handler struct{ service identityservice.Service }

var _ controller.AuthenticationController = (*handler)(nil)

func New(service identityservice.Service) controller.AuthenticationController {
	return &handler{service: service}
}

func (h *handler) Login(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[identityauth.LoginRequest, identityauth.LoginGrant]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: 16 * 1024,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input identityauth.LoginRequest) (corepipeline.Result[identityauth.LoginGrant], error) {
			result, err := h.service.Login(ctx, input.RequestBody)
			return corepipeline.OK(result), err
		},
	})
}
