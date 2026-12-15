package impl

import (
	"context"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	identityaccessor "grovehub/services/integration/internal/app/accessor/identity"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	"net/http"
)

type RouteVerifier struct {
	webhookEnabled  bool
	webhookVerifier webhookrestricted.PushVerifier
	registry        authorization.Verifier
	identity        identityaccessor.Accessor
}

func NewRouteVerifier(enabled bool, verifier webhookrestricted.PushVerifier, registry authorization.Verifier, identity identityaccessor.Accessor) *RouteVerifier {
	return &RouteVerifier{enabled, verifier, registry, identity}
}

var _ coregateway.WorkloadVerifier = (*RouteVerifier)(nil)

func (module *RouteVerifier) VerifyRouteWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if policy.RequireProvider {
		if policy.Capability != "" || policy.RequireActor || policy.RequireAuthorization || policy.TargetScope != "" {
			return nil, coregateway.ErrWorkloadDenied
		}
		return module.VerifyWorkload(ctx, request)
	}
	if policy.Capability == "" || ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || utils.IsNull(module.registry) {
		return nil, coregateway.ErrWorkloadDenied
	}
	if request.URL.RawPath != "" || request.URL.ForceQuery {
		return nil, coregateway.ErrWorkloadDenied
	}
	if policy.Capability == authorizationconstants.OAuthCallbackCapability {
		return module.verifyOAuthCallback(ctx, request)
	}
	if policy.Capability == "integration.mail.reconciliation.read" {
		if request.Method != http.MethodPost || request.URL.Path != "/integrations/restricted/mail/reconciliation/search" ||
			request.Pattern != "POST /integrations/restricted/mail/reconciliation/search" || request.URL.RawQuery != "" ||
			len(request.Header.Values("X-GH-Project-ID")) != 0 {
			return nil, coregateway.ErrWorkloadDenied
		}
		return module.authorizeWorkload(ctx, request, scope.Target{Level: scope.Platform}, policy.Capability, true)
	}
	if policy.Capability == "internal.integration.catalog.read" {
		if request.Method != http.MethodGet || request.URL.Path != "/integrations/restricted/providers" ||
			request.Pattern != "GET /integrations/restricted/providers" || request.URL.RawQuery != "" ||
			(request.Body != nil && request.Body != http.NoBody) || request.ContentLength != 0 || len(request.TransferEncoding) != 0 ||
			len(request.Header.Values("X-GH-Project-ID")) != 0 || len(request.Header.Values("Cookie")) != 0 {
			return nil, coregateway.ErrWorkloadDenied
		}
		proof := request.Header.Values("X-GH-Identity-Proof")
		if len(proof) == 0 {
			return module.authorizeWorkload(ctx, request, scope.Target{Level: scope.Platform}, policy.Capability, false)
		}
		return module.verifyActorWorkload(ctx, request, "integration.providers")
	}
	if policy.RequireActor {
		return module.verifyActorWorkload(ctx, request, policy.Capability)
	}
	var target scope.Target
	switch scope.Level(policy.TargetScope) {
	case scope.Platform:
		target.Level = scope.Platform
	case scope.Project:
		target.Level = scope.Project
		if policy.TargetProjectSource != "" {
			target.ProjectID = request.PathValue(policy.TargetProjectSource)
		} else {
			values := request.Header.Values("X-GH-Project-ID")
			if len(values) == 1 {
				target.ProjectID = values[0]
			}
		}
	case scope.Tenant:
		target.Level = scope.Tenant
		if policy.TargetProjectSource != "" {
			target.ProjectID = request.PathValue(policy.TargetProjectSource)
		}
		if policy.TargetTenantSource != "" {
			target.TenantID = request.PathValue(policy.TargetTenantSource)
		}
		if target.ProjectID == "" {
			values := request.Header.Values("X-GH-Project-ID")
			if len(values) == 1 {
				target.ProjectID = values[0]
			}
		}
		if target.TenantID == "" {
			values := request.Header.Values("X-GH-Tenant-ID")
			if len(values) == 1 {
				target.TenantID = values[0]
			}
		}
	default:
		return nil, coregateway.ErrWorkloadDenied
	}
	return module.authorizeWorkload(ctx, request, target, policy.Capability, false)
}
