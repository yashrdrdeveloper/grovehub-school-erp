package helpers

import (
	"context"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted/constants"
	"grovehub/services/registry/client/authorization"
)

func Run[Q request.Contract, R any](w http.ResponseWriter, r *http.Request, verifier authorization.Verifier, permission string, config pipeline.StructConfig[Q, R]) {
	ctx, cancel := context.WithTimeout(r.Context(), constants.RequestTimeout)
	defer cancel()

	policy := authorization.RoutePolicy{
		Level:        scope.Project,
		ProjectParam: constants.ProjectParam,
		Capability:   permission,
	}
	config.Decode = func(r *http.Request, destination any) error {
		r.Body = http.MaxBytesReader(w, r.Body, constants.MaxBodyBytes)
		return corehttp.DecodeStrictJSON(r, destination)
	}
	config.StrictQuery = true
	config.InvalidRequestBody = definitions.ProjectActivityInvalid
	config.InvalidParams = definitions.ProjectActivityInvalid
	config.InvalidQuery = definitions.ProjectActivityInvalid
	config.Fallback = definitions.ProjectActivityUnavailable

	authorization.Protect(verifier, policy, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pipeline.RunStruct(w, r, config)
	})).ServeHTTP(w, r.WithContext(ctx))
}
