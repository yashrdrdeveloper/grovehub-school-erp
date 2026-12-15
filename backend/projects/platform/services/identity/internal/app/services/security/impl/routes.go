package impl

import (
	"context"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	"net/http"
	"strings"
)

type RouteVerifier struct {
	registry authorization.Verifier
	verifier security.AccessVerifier
	policy   routepolicy.Authorizer
}

func NewRouteVerifier(registry authorization.Verifier, verifier security.AccessVerifier, policy routepolicy.Authorizer) *RouteVerifier {
	return &RouteVerifier{registry, verifier, policy}
}
func (module *RouteVerifier) VerifyRouteWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || utils.IsNull(module.registry) || request == nil || request.URL == nil || policy.Capability == "" || utils.IsNull(module.policy) {
		return nil, coregateway.ErrWorkloadDenied
	}
	if policy.RequireActor {
		if policy.AuthorizationRoute == "" {
			return nil, coregateway.ErrWorkloadDenied
		}
		return delegation.Verify(ctx, request, module.registry, module.verifier, policy.Capability,
			func(verified context.Context, _ session.Principal, _ string) error {
				return module.policy.Authorize(verified, policy.AuthorizationRoute)
			})
	}
	var target scope.Target
	switch policy.TargetScope {
	case string(scope.Platform):
		target.Level = scope.Platform
	case string(scope.Project):
		project := request.Header.Values(authconstants.ProjectIDHeader)
		if len(project) != 1 || project[0] == "" {
			return nil, coregateway.ErrWorkloadDenied
		}
		target = scope.Target{Level: scope.Project, ProjectID: project[0]}
	default:
		return nil, coregateway.ErrWorkloadDenied
	}
	authorizationRequest := request
	if policy.RequireIdentityProof || len(request.Header.Values(authconstants.IdentityProofHeader)) > 0 {
		authorizationRequest = request.Clone(ctx)
		proof := authorizationRequest.Header.Values(authconstants.IdentityProofHeader)
		if len(proof) != 1 || proof[0] == "" || len(proof[0]) > authconstants.MaximumIdentityProofBytes || strings.ContainsAny(proof[0], " \t\r\n,;") {
			return nil, coregateway.ErrWorkloadDenied
		}
		authorizationRequest.Header.Del(authconstants.IdentityProofHeader)
	}
	verified, err := authorization.AuthorizeHTTP(ctx, authorizationRequest, module.registry, authorization.HTTPPolicy{Target: target, Capability: policy.Capability})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	request.Header.Del(authconstants.ProjectIDHeader)
	return verified, nil
}

func (module *RouteVerifier) AdaptIdentityProof(writer http.ResponseWriter, request *http.Request, policy platformbootstrap.RoutePolicy, ctx context.Context) bool {
	if ctx == nil || ctx.Err() != nil || policy.IdentityProofTarget == "" || request == nil {
		http.Error(writer, authconstants.InvalidProofTargetMessage, http.StatusForbidden)
		return false
	}
	execution, ok := scope.From(ctx)
	if !ok || execution.Capability != policy.Capability || string(execution.Target.Level) != policy.TargetScope {
		http.Error(writer, authconstants.RejectedProofScopeMessage, http.StatusForbidden)
		return false
	}
	values := request.Header.Values(authconstants.IdentityProofHeader)
	if len(values) != 1 || values[0] == "" || len(values[0]) > authconstants.MaximumIdentityProofBytes || strings.ContainsAny(values[0], " \t\r\n,;") {
		http.Error(writer, authconstants.RejectedProofMessage, http.StatusForbidden)
		return false
	}
	kind, value, found := strings.Cut(policy.IdentityProofTarget, authconstants.ProofTokenSeparator)
	if !found || value == "" {
		http.Error(writer, authconstants.InvalidProofValueMessage, http.StatusForbidden)
		return false
	}
	proof := values[0]
	var cookieName string
	if kind == authconstants.ProofTargetCookie {
		cookieName = map[string]string{authconstants.ProofKindRefresh: session.RefreshCookie, authconstants.ProofKindReset: session.ResetCookie, authconstants.ProofKindSetup: session.SetupCookie}[value]
		if cookieName == "" {
			http.Error(writer, authconstants.InvalidProofCookieMessage, http.StatusForbidden)
			return false
		}
	} else if kind == authconstants.ProofTargetBearer {
		if value != authconstants.ProofKindRecovery && value != authconstants.ProofKindInvitation {
			http.Error(writer, authconstants.InvalidProofSchemeMessage, http.StatusForbidden)
			return false
		}
	} else {
		http.Error(writer, authconstants.InvalidProofValueMessage, http.StatusForbidden)
		return false
	}
	request.Header.Del(authconstants.IdentityProofHeader)
	request.Header.Del(authconstants.CookieHeader)
	request.Header.Del(authconstants.AuthorizationHeader)
	switch kind {
	case authconstants.ProofTargetCookie:
		request.AddCookie(&http.Cookie{Name: cookieName, Value: proof})
	case authconstants.ProofTargetBearer:
		request.Header.Set(authconstants.AuthorizationHeader, value+authconstants.BearerSeparator+proof)
	}
	return true
}
