package impl

import (
	"context"
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/controller/integration/identity/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/controller/integration/identity/restricted/constants"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/services/identity"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

const maxBodyBytes int64 = 1 << 20

type controller struct{ service identity.Service }

var _ restricted.IdentityController = (*controller)(nil)

func New(service identity.Service) restricted.IdentityController {
	return &controller{service: service}
}

func (c *controller) CreateAccount(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[account.CreateContract, account.CreateResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: maxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input account.CreateContract) (corepipeline.Result[account.CreateResult], error) {
			result, err := c.service.CreateAccount(ctx, input)
			return corepipeline.Created(result), err
		},
	})
}

func (c *controller) GetAccount(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[account.GetRequest, account.Account]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input account.GetRequest) (corepipeline.Result[account.Account], error) {
			result, err := c.service.GetAccount(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) SearchAccounts(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[account.SearchRequest, search.Result[account.Account]]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: maxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input account.SearchRequest) (corepipeline.Result[search.Result[account.Account]], error) {
			result, err := c.service.SearchAccounts(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) RegisterCapabilities(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[projectcatalog.RegisterContract, projectcatalog.Result]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: maxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input projectcatalog.RegisterContract) (corepipeline.Result[projectcatalog.Result], error) {
			result, err := c.service.RegisterCapabilities(ctx, input.RequestBody)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) ActivateCapabilities(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[projectcatalog.ActivateContract, projectcatalog.ActivationResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: maxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input projectcatalog.ActivateContract) (corepipeline.Result[projectcatalog.ActivationResult], error) {
			result, err := c.service.ActivateCapabilities(ctx, input.RequestBody)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) SetEntitlement(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[projectcatalog.EntitlementContract, projectcatalog.EntitlementResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: maxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input projectcatalog.EntitlementContract) (corepipeline.Result[projectcatalog.EntitlementResult], error) {
			result, err := c.service.SetEntitlement(ctx, input.RequestBody)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) ProvisionCapabilities(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[projectcatalog.ProvisionContract, projectcatalog.ProvisionResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: maxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input projectcatalog.ProvisionContract) (corepipeline.Result[projectcatalog.ProvisionResult], error) {
			result, err := c.service.ProvisionCapabilities(ctx, input.RequestBody)
			return corepipeline.OK(result), err
		},
	})
}
