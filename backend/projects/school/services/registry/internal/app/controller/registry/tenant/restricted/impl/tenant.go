package impl

import (
	"context"
	"net/http"

	tenantcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/tenant/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/tenant/restricted/constants"
	tenantservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/tenant"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	tenantdto "grovehub/services/registry/client/tenant/dto"
)

type controller struct{ service tenantservice.Service }

var _ tenantcontroller.TenantController = (*controller)(nil)

func New(service tenantservice.Service) tenantcontroller.TenantController {
	return &controller{service: service}
}

func (c *controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[tenantdto.GetRequest, tenantdto.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input tenantdto.GetRequest) (corepipeline.Result[tenantdto.Response], error) {
			result, err := c.service.Get(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) Create(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[tenantdto.CreateRequest, tenantdto.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest, InvalidQuery: constants.InvalidRequest,
		StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input tenantdto.CreateRequest) (corepipeline.Result[tenantdto.Response], error) {
			result, err := c.service.Create(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) ChangeStatus(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[tenantdto.StatusRequest, tenantdto.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest, InvalidQuery: constants.InvalidRequest,
		StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input tenantdto.StatusRequest) (corepipeline.Result[tenantdto.Response], error) {
			result, err := c.service.ChangeStatus(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
