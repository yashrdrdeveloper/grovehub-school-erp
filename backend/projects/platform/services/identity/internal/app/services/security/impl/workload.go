package impl

import (
	"context"
	"net/http"
	"strings"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/constants/authentication"
)

func (module *RouteVerifier) verifyRegistryWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if policy.Capability == "" || policy.TargetScope == "" {
		return nil, coregateway.ErrWorkloadDenied
	}
	var target scope.Target
	switch policy.TargetScope {
	case string(scope.Platform):
		target.Level = scope.Platform
	case string(scope.Project):
		project := request.Header.Values(authentication.ProjectIDHeader)
		if len(project) != 1 || project[0] == "" {
			return nil, coregateway.ErrWorkloadDenied
		}
		target = scope.Target{Level: scope.Project, ProjectID: project[0]}
	default:
		return nil, coregateway.ErrWorkloadDenied
	}
	authorizationRequest := request
	if policy.RequireIdentityProof || len(request.Header.Values(authentication.IdentityProofHeader)) > 0 {
		authorizationRequest = request.Clone(ctx)
		proof := authorizationRequest.Header.Values(authentication.IdentityProofHeader)
		if len(proof) != 1 || proof[0] == "" || len(proof[0]) > authentication.MaximumIdentityProofBytes || strings.ContainsAny(proof[0], " \t\r\n,;") {
			return nil, coregateway.ErrWorkloadDenied
		}
		authorizationRequest.Header.Del(authentication.IdentityProofHeader)
	}
	verified, err := authorization.AuthorizeHTTP(ctx, authorizationRequest, module.registry, authorization.HTTPPolicy{Target: target, Capability: policy.Capability})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	request.Header.Del(authentication.ProjectIDHeader)
	return verified, nil
}
