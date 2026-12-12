package helpers

import (
	"context"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/registry/internal/app/constants/error"
	"grovehub/services/registry/internal/app/controller/constants"
)

// Policy is constructed by the controller, never decoded from the caller.
type Policy = authorization.HTTPPolicy

func ProjectTarget(r *http.Request) scope.Target {
	return scope.Target{Level: scope.Project, ProjectID: r.PathValue(constants.ProjectIDParam)}
}

func TenantTarget(r *http.Request) scope.Target {
	return scope.Target{Level: scope.Tenant, ProjectID: r.PathValue(constants.ProjectIDParam), TenantID: r.PathValue(constants.TenantIDParam)}
}

func Authorize(ctx context.Context, r *http.Request, verifier authorization.Verifier, policy Policy) (context.Context, error) {
	return authorization.AuthorizeHTTP(ctx, r, verifier, policy)
}

// Run verifies the route-owned policy before parsing the request or invoking a service.
func Run[Q request.Contract, R any](w http.ResponseWriter, r *http.Request, verifier authorization.Verifier, policy Policy, config pipeline.StructConfig[Q, R]) {
	w.Header().Set(constants.CacheControlHeader, constants.NoStoreCacheControl)
	ctx, cancel := context.WithTimeout(r.Context(), constants.RequestTimeout)
	defer cancel()

	verified, err := Authorize(ctx, r, verifier, policy)
	if err != nil {
		_ = corehttp.WriteErrorContext(r.Context(), w, http.StatusForbidden, definitions.Forbidden)
		return
	}

	config.Decode = func(r *http.Request, destination any) error {
		r.Body = http.MaxBytesReader(w, r.Body, constants.MaxBodyBytes)
		return corehttp.DecodeStrictJSON(r, destination)
	}
	config.StrictQuery = true
	config.InvalidQuery = definitions.Invalid
	config.InvalidRequestBody = definitions.Invalid
	config.InvalidParams = definitions.Invalid
	config.Fallback = definitions.Unavailable
	pipeline.RunStruct(w, r.WithContext(verified), config)
}
