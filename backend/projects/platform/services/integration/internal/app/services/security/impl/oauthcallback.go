package impl

import (
	"context"
	"encoding/base64"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	"net/http"
	"net/url"
)

func (module *RouteVerifier) verifyOAuthCallback(ctx context.Context, request *http.Request) (context.Context, error) {
	if request.Method != http.MethodGet || request.URL.RawPath != "" ||
		(request.Pattern != integrationconstants.OAuthPublicCallbackRoutePattern &&
			request.Pattern != integrationconstants.OAuthRestrictedCallbackRoutePattern) ||
		(request.URL.Path != integrationconstants.OAuthPublicGmailCallbackPath &&
			request.URL.Path != integrationconstants.OAuthPublicOutlookCallbackPath &&
			request.URL.Path != integrationconstants.OAuthRestrictedGmailCallbackPath &&
			request.URL.Path != integrationconstants.OAuthRestrictedOutlookCallbackPath) {
		return nil, coregateway.ErrWorkloadDenied
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || len(query) != integrationconstants.OAuthCallbackQueryParameterCount || len(query[integrationconstants.OAuthCodeQuery]) != integrationconstants.OAuthSingleQueryValueCount || len(query[integrationconstants.OAuthStateQuery]) != integrationconstants.OAuthSingleQueryValueCount ||
		len(query.Get(integrationconstants.OAuthCodeQuery)) == 0 || len(query.Get(integrationconstants.OAuthCodeQuery)) > integrationconstants.OAuthCallbackCodeMaximumBytes {
		return nil, coregateway.ErrWorkloadDenied
	}
	state, err := base64.RawURLEncoding.Strict().DecodeString(query.Get(integrationconstants.OAuthStateQuery))
	if err != nil || len(state) != integrationconstants.OAuthCallbackStateBytes {
		return nil, coregateway.ErrWorkloadDenied
	}
	project, ok := delegation.SingleSecret(request.Header.Values(integrationconstants.ProjectIDHeader))
	if !ok || utils.ValidateUUID(project) != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Project, ProjectID: project}
	verified, err := authorization.AuthorizeHTTP(ctx, request, module.registry, authorization.HTTPPolicy{Target: target, Capability: authorizationconstants.OAuthCallbackCapability})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, authorizationconstants.OAuthCallbackCapability)
	if err != nil || execution.CallerProjectID != project {
		return nil, coregateway.ErrWorkloadDenied
	}
	request.Header.Del(integrationconstants.ProjectIDHeader)
	return verified, nil
}
