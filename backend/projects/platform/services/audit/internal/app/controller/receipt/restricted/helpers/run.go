package helpers

import (
	"context"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/controller/receipt/restricted/constants"
	"grovehub/services/registry/client/authorization"
)

func Run[Q request.Contract, R any](w http.ResponseWriter, r *http.Request, verifier authorization.Verifier, permission string, config pipeline.StructConfig[Q, R]) {
	ctx, cancel := context.WithTimeout(r.Context(), constants.RequestTimeout)
	defer cancel()

	policy := authorization.RoutePolicy{
		Level:        scope.Tenant,
		ProjectParam: constants.ProjectParam,
		Capability:   permission,
		TenantParam: constants.TenantParam,
		// Evidence remains available after tenant disablement; live exact grants are mandatory.
		AllowInactiveTarget: true,
	}
	config.Decode = func(r *http.Request, destination any) error {
		r.Body = http.MaxBytesReader(w, r.Body, constants.MaxBodyBytes)
		return corehttp.DecodeStrictJSON(r, destination)
	}
	config.StrictQuery = true
	config.InvalidRequestBody = constants.Invalid
	config.InvalidParams = constants.Invalid
	config.InvalidQuery = constants.Invalid
	config.Fallback = constants.Unavailable

	authorization.Protect(verifier, policy, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pipeline.RunStruct(w, r, config)
	})).ServeHTTP(w, r.WithContext(ctx))
}
