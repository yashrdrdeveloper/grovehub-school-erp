package impl

import (
	"context"
	"net/http"

	projectcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/project/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/project/restricted/constants"
	projectservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/project"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	projectdto "grovehub/services/registry/client/project/dto"
)

type controller struct{ service projectservice.Service }

var _ projectcontroller.ProjectController = (*controller)(nil)

func New(service projectservice.Service) projectcontroller.ProjectController {
	return &controller{service: service}
}

func (c *controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[projectdto.GetRequest, projectdto.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input projectdto.GetRequest) (corepipeline.Result[projectdto.Response], error) {
			result, err := c.service.Get(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) ChangeStatus(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[projectdto.StatusRequest, projectdto.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest, InvalidQuery: constants.InvalidRequest,
		StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input projectdto.StatusRequest) (corepipeline.Result[projectdto.Response], error) {
			result, err := c.service.ChangeStatus(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
