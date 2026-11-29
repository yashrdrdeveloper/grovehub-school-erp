package helpers

import (
	"context"
	"net/http"
	"strings"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	"grovehub/services/registry/internal/app/controller/constants"
)

// Policy is constructed by the controller, never decoded from the caller.
type Policy struct {
	Target scope.Target
	Capability string
	AllowInactiveTarget bool
}

func ProjectTarget(r *http.Request) scope.Target {
	return scope.Target{Level: scope.Project, ProjectID: r.PathValue(constants.ProjectIDParam)}
}

func TenantTarget(r *http.Request) scope.Target {
	return scope.Target{Level: scope.Tenant, ProjectID: r.PathValue(constants.ProjectIDParam), TenantID: r.PathValue(constants.TenantIDParam)}
}

func Authorize(ctx context.Context, r *http.Request, verifier authorization.Client, policy Policy) (context.Context, error) {
	if ctx == nil || r == nil || r.URL == nil || verifier == nil {
		return nil, scope.ErrDenied
	}
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return nil, scope.ErrDenied
	}
	scheme, token, ok := strings.Cut(values[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \t\r\n,") {
		return nil, scope.ErrDenied
	}
	verified, err := verifier.Verify(ctx, authorization.Request{
		Token: token,
		Target: policy.Target,
		Capability: policy.Capability,
		Method: r.Method,
		RequestURI: r.URL.RequestURI(),
		AllowInactiveTarget: policy.AllowInactiveTarget,
	})
	if err != nil {
		return nil, scope.ErrDenied
	}
	execution, err := scope.Require(verified, policy.Target, policy.Capability)
	if err != nil || execution.PrincipalType != scope.Workload {
		return nil, scope.ErrDenied
	}
	return verified, nil
}

// Run verifies the route-owned policy before parsing the request or invoking a service.
func Run[Q request.Contract, R any](w http.ResponseWriter, r *http.Request, verifier authorization.Client, policy Policy, config pipeline.StructConfig[Q, R]) {
	w.Header().Set("Cache-Control", "no-store")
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
	config.InvalidRequestBody = definitions.Invalid
	config.InvalidParams = definitions.Invalid
	config.Fallback = definitions.Unavailable
	pipeline.RunStruct(w, r.WithContext(verified), config)
}
