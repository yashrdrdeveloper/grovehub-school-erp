package impl

import (
	"context"
	"net/http"
	"time"

	coreerrors "grovehub/libs/core/errors"
	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/audit/internal/app/constants/receipt"
	"grovehub/services/audit/internal/app/controller/receipt/restricted"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt"
	"grovehub/services/registry/client/authorization"
)

var invalid = coreerrors.NewDefinition("AUDIT_RECEIPT_INVALID", "Invalid receipt request", http.StatusBadRequest)
var unavailable = coreerrors.NewDefinition("AUDIT_RECEIPT_UNAVAILABLE", "Receipt storage unavailable", http.StatusServiceUnavailable)

type controller struct {
	service receipt.Service
	verifier authorization.Verifier
}

func New(service receipt.Service, verifier authorization.Verifier) restricted.ReceiptController {
	return &controller{service: service, verifier: verifier}
}

func target(projectID, tenantID string) scope.Target {
	return scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
}

func run[Q request.Contract, R any](w http.ResponseWriter, r *http.Request, verifier authorization.Verifier, permission string, config pipeline.StructConfig[Q, R]) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	policy := authorization.RoutePolicy{
		Level: scope.Tenant, ProjectParam: "projectId", TenantParam: "tenantId",
		Capability: permission,
		// Evidence remains writable/readable after tenant disablement; live exact grants are still mandatory.
		AllowInactiveTarget: true,
	}
	config.Decode = func(r *http.Request, destination any) error {
		r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
		return corehttp.DecodeStrictJSON(r, destination)
	}
	config.StrictQuery = true
	config.InvalidRequestBody = invalid
	config.InvalidParams = invalid
	config.InvalidQuery = invalid
	config.Fallback = unavailable
	authorization.Protect(verifier, policy, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pipeline.RunStruct(w, r, config)
	})).ServeHTTP(w, r.WithContext(ctx))
}

func (c *controller) Write(w http.ResponseWriter, r *http.Request) {
	run(w, r, c.verifier, capability.WriteCapability, pipeline.StructConfig[dto.WriteRequest, pipeline.Empty]{
		Service: func(ctx context.Context, input dto.WriteRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), c.service.Write(ctx, target(input.Params.ProjectID, input.Params.TenantID), input.RequestBody)
		},
	})
}

func (c *controller) Get(w http.ResponseWriter, r *http.Request) {
	run(w, r, c.verifier, capability.ReadCapability, pipeline.StructConfig[dto.GetRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.GetRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Get(ctx, target(input.Params.ProjectID, input.Params.TenantID), input.Params.ExecutionID)
			return pipeline.OK(value), err
		},
	})
}

func (c *controller) Search(w http.ResponseWriter, r *http.Request) {
	run(w, r, c.verifier, capability.ReadCapability, pipeline.StructConfig[dto.SearchRequest, dto.SearchPage]{
		Service: func(ctx context.Context, input dto.SearchRequest) (pipeline.Result[dto.SearchPage], error) {
			value, err := c.service.Search(ctx, target(input.Params.ProjectID, input.Params.TenantID), input.RequestBody)
			return pipeline.OK(value), err
		},
	})
}
