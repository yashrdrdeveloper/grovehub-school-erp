package impl

import (
	"context"
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/registry/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/registry/restricted/constants"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/registry"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

const maxBodyBytes int64 = 1 << 20

type controller struct{ service registry.Service }

var _ restricted.RegistryController = (*controller)(nil)

func New(service registry.Service) restricted.RegistryController {
	return &controller{service: service}
}

func (c *controller) GetProject(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[project.GetRequest, project.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input project.GetRequest) (corepipeline.Result[project.Response], error) {
			result, err := c.service.GetProject(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
func (c *controller) ChangeProjectStatus(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[project.StatusRequest, project.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest, InvalidQuery: constants.InvalidRequest,
		StrictQuery: true, MaxBodyBytes: maxBodyBytes, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input project.StatusRequest) (corepipeline.Result[project.Response], error) {
			result, err := c.service.ChangeProjectStatus(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
func (c *controller) GetTenant(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[tenant.GetRequest, tenant.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input tenant.GetRequest) (corepipeline.Result[tenant.Response], error) {
			result, err := c.service.GetTenant(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
func (c *controller) CreateTenant(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[tenant.CreateRequest, tenant.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest, InvalidQuery: constants.InvalidRequest,
		StrictQuery: true, MaxBodyBytes: maxBodyBytes, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input tenant.CreateRequest) (corepipeline.Result[tenant.Response], error) {
			result, err := c.service.CreateTenant(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
func (c *controller) ChangeTenantStatus(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[tenant.StatusRequest, tenant.Response]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest, InvalidQuery: constants.InvalidRequest,
		StrictQuery: true, MaxBodyBytes: maxBodyBytes, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input tenant.StatusRequest) (corepipeline.Result[tenant.Response], error) {
			result, err := c.service.ChangeTenantStatus(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
