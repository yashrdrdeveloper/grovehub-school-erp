package impl

import (
	"context"
	"net/http"

	accountcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/account/protected"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/account/protected/constants"
	accountservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/account"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
)

type controller struct{ service accountservice.Service }

var _ accountcontroller.AccountController = (*controller)(nil)

func New(service accountservice.Service) accountcontroller.AccountController {
	return &controller{service: service}
}

func (c *controller) Create(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[accountdto.CreateContract, accountdto.CreateResult]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input accountdto.CreateContract) (corepipeline.Result[accountdto.CreateResult], error) {
			result, err := c.service.Create(ctx, input)
			return corepipeline.Created(result), err
		},
	})
}

func (c *controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[accountdto.GetRequest, accountdto.Account]{
		Decode: corehttp.DecodeStrictJSON, InvalidParams: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input accountdto.GetRequest) (corepipeline.Result[accountdto.Account], error) {
			result, err := c.service.Get(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) Search(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[accountdto.SearchRequest, search.Result[accountdto.Account]]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: constants.MaxBodyBytes,
		Fallback: constants.OperationFailed,
		Service: func(ctx context.Context, input accountdto.SearchRequest) (corepipeline.Result[search.Result[accountdto.Account]], error) {
			result, err := c.service.Search(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
