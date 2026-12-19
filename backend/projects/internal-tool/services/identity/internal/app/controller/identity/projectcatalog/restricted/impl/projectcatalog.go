package impl

import (
	"context"
	"net/http"

	catalogcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/projectcatalog/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/projectcatalog/restricted/constants"
	catalogservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/projectcatalog"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type controller struct{ service catalogservice.Service }

var _ catalogcontroller.ProjectCatalogController = (*controller)(nil)

func New(service catalogservice.Service) catalogcontroller.ProjectCatalogController {
	return &controller{service: service}
}

func (c *controller) Register(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[catalogdto.RegisterContract, catalogdto.Result]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input catalogdto.RegisterContract) (corepipeline.Result[catalogdto.Result], error) {
			result, err := c.service.Register(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) Activate(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[catalogdto.ActivateContract, catalogdto.ActivationResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input catalogdto.ActivateContract) (corepipeline.Result[catalogdto.ActivationResult], error) {
			result, err := c.service.Activate(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) SetEntitlement(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[catalogdto.EntitlementContract, catalogdto.EntitlementResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input catalogdto.EntitlementContract) (corepipeline.Result[catalogdto.EntitlementResult], error) {
			result, err := c.service.SetEntitlement(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) Provision(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[catalogdto.ProvisionContract, catalogdto.ProvisionResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input catalogdto.ProvisionContract) (corepipeline.Result[catalogdto.ProvisionResult], error) {
			result, err := c.service.Provision(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
