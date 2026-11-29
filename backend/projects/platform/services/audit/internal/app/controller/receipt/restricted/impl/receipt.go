package impl

import (
	"context"
	"net/http"
	"time"

	coreerrors "grovehub/libs/core/errors"
	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/audit/internal/app/constants/receipt"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt"
	"grovehub/services/registry/client/authorization"
)

const root = "/audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts"

var invalid = coreerrors.NewDefinition("AUDIT_RECEIPT_INVALID", "Invalid receipt request", http.StatusBadRequest)
var unavailable = coreerrors.NewDefinition("AUDIT_RECEIPT_UNAVAILABLE", "Receipt storage unavailable", http.StatusServiceUnavailable)

func Register(mux *http.ServeMux, service receipt.Service, verifier authorization.Verifier) {
	policy := authorization.RoutePolicy{
		Level: scope.Tenant, ProjectParam: "projectId", TenantParam: "tenantId",
		Capability: capability.WriteCapability,
	}
	mux.Handle("POST "+root, authorization.Protect(verifier, policy, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		pipeline.RunStruct(w, r.WithContext(ctx), pipeline.StructConfig[dto.WriteRequest, pipeline.Empty]{
			Decode: func(r *http.Request, destination any) error {
				r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
				return corehttp.DecodeStrictJSON(r, destination)
			},
			StrictQuery: true,
			InvalidRequestBody: invalid, InvalidParams: invalid, InvalidQuery: invalid, Fallback: unavailable,
			Service: func(ctx context.Context, input dto.WriteRequest) (pipeline.Result[pipeline.Empty], error) {
				return pipeline.NoContent(), service.Write(ctx, scope.Target{
					Level: scope.Tenant, ProjectID: input.Params.ProjectID, TenantID: input.Params.TenantID,
				}, input.RequestBody)
			},
		})
	})))
	policy.Capability = capability.ReadCapability
	mux.Handle("GET "+root+"/{executionId}", authorization.Protect(verifier, policy, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		pipeline.RunStruct(w, r.WithContext(ctx), pipeline.StructConfig[dto.GetRequest, dto.Response]{
			StrictQuery: true, InvalidParams: invalid, InvalidQuery: invalid, Fallback: unavailable,
			Service: func(ctx context.Context, input dto.GetRequest) (pipeline.Result[dto.Response], error) {
				result, err := service.Get(ctx, scope.Target{
					Level: scope.Tenant, ProjectID: input.Params.ProjectID, TenantID: input.Params.TenantID,
				}, input.Params.ExecutionID)
				return pipeline.OK(result), err
			},
		})
	})))
}
