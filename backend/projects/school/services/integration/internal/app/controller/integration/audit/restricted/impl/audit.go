package impl

import (
	"context"
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/audit/restricted"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/audit/restricted/constants"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/audit"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type controller struct{ service audit.Service }

var _ restricted.IntegrationAuditController = (*controller)(nil)

func New(service audit.Service) restricted.IntegrationAuditController {
	return &controller{service: service}
}

func (c *controller) SearchActivity(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControlHeader, constants.NoStore)
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[auditactivity.SearchRequest, auditactivity.Page]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery:       constants.InvalidRequest,
		StrictQuery:        true,
		MaxBodyBytes:       constants.MaxSearchBodyBytes,
		Fallback:           constants.OperationFailed,
		Service: func(ctx context.Context, input auditactivity.SearchRequest) (corepipeline.Result[auditactivity.Page], error) {
			result, err := c.service.SearchActivity(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) WriteProjectActivity(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[auditproject.WriteRequest, corepipeline.Empty]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidParams:      constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery:       constants.InvalidRequest,
		StrictQuery:        true,
		MaxBodyBytes:       constants.MaxSearchBodyBytes,
		Fallback:           constants.OperationFailed,
		Service: func(ctx context.Context, input auditproject.WriteRequest) (corepipeline.Result[corepipeline.Empty], error) {
			_, err := c.service.WriteProjectActivity(ctx, input)
			return corepipeline.NoContent(), err
		},
	})
}

func (c *controller) SearchProjectActivities(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[auditproject.SearchRequest, auditproject.SearchPage]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidParams:      constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery:       constants.InvalidRequest,
		StrictQuery:        true,
		MaxBodyBytes:       constants.MaxSearchBodyBytes,
		Fallback:           constants.OperationFailed,
		Service: func(ctx context.Context, input auditproject.SearchRequest) (corepipeline.Result[auditproject.SearchPage], error) {
			result, err := c.service.SearchProjectActivities(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) WriteReceipt(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[auditreceipt.WriteRequest, corepipeline.Empty]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidParams:      constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery:       constants.InvalidRequest,
		StrictQuery:        true,
		MaxBodyBytes:       constants.MaxSearchBodyBytes,
		Fallback:           constants.OperationFailed,
		Service: func(ctx context.Context, input auditreceipt.WriteRequest) (corepipeline.Result[corepipeline.Empty], error) {
			_, err := c.service.WriteReceipt(ctx, input)
			return corepipeline.NoContent(), err
		},
	})
}

func (c *controller) GetReceipt(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[auditreceipt.GetRequest, auditreceipt.Response]{
		Decode:        corehttp.DecodeStrictJSON,
		InvalidParams: constants.InvalidRequest,
		InvalidQuery:  constants.InvalidRequest,
		StrictQuery:   true,
		Fallback:      constants.OperationFailed,
		Service: func(ctx context.Context, input auditreceipt.GetRequest) (corepipeline.Result[auditreceipt.Response], error) {
			result, err := c.service.GetReceipt(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

func (c *controller) SearchReceipts(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[auditreceipt.SearchRequest, auditreceipt.SearchPage]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidParams:      constants.InvalidRequest,
		InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery:       constants.InvalidRequest,
		StrictQuery:        true,
		MaxBodyBytes:       constants.MaxSearchBodyBytes,
		Fallback:           constants.OperationFailed,
		Service: func(ctx context.Context, input auditreceipt.SearchRequest) (corepipeline.Result[auditreceipt.SearchPage], error) {
			result, err := c.service.SearchReceipts(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
