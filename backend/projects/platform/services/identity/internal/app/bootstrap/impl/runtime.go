package impl

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"gorm.io/gorm"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	permissionclient "grovehub/services/identity/client/permissions"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/workers"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	projectcatalog "grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	identityroutes "grovehub/services/identity/internal/app/routes"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type runtime struct {
	logger           *slog.Logger
	routes           controllerGraph
	projectCatalog   projectcatalog.ProjectCatalogController
	client           accountclient.Client
	permissions      permissionclient.Client
	registrar        permissionclient.Registrar
	verifier         security.AccessVerifier
	policy           routepolicy.Authorizer
	worker           workers.Handle
	invitationWorker invitation.WorkerRunner
	db               *gorm.DB
	tenantState      session.TenantStateLookup
	registry         authorization.Verifier
	startOnce        sync.Once
	reconcileStop    func()
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) Routes() platformbootstrap.Routes {
	registered := identityroutes.PlatformRoutes(
		module.routes.publicAuth,
		module.routes.protectedAuth,
		module.routes.publicActivation,
		module.routes.protectedAccount,
		module.routes.roleController,
		module.routes.accountroleController,
		module.routes.approvalController,
		module.routes.capabilityController,
		module.projectCatalog,
		sessioncontroller.New(module.verifier),
	)
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = module.verifyRouteWorkload
		}
		if registered[index].Policy.RequireIdentityProof {
			registered[index].IdentityProofAdapter = module.adaptIdentityProof
		}
	}
	// The public contract document and generated project SDKs still address
	// Identity endpoints under /identity/restricted. Keep those service-owned
	// paths as aliases while the canonical descriptors distinguish public and
	// protected ingress tiers. Every alias carries the exact same owner policy,
	// route limiter, proof adapter, and workload verifier.
	aliases := make(platformbootstrap.Routes, 0, len(registered))
	for _, route := range registered {
		legacy := route
		switch {
		case strings.HasPrefix(route.Pattern, "/identity/public/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/identity/public/", "/identity/restricted/", 1)
		case strings.HasPrefix(route.Pattern, "/identity/protected/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/identity/protected/", "/identity/restricted/", 1)
		default:
			continue
		}
		legacy.Access = platformbootstrap.Restricted
		legacy.Exposure = platformbootstrap.Internal
		legacy.Policy.RequireWorkload = true
		legacy.Policy.RequireAuthorization = false
		legacy.WorkloadVerifier = module.verifyRouteWorkload
		aliases = append(aliases, legacy)
	}
	return append(registered, aliases...)
}

func (module *runtime) verifyRouteWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if module.registry == nil || request == nil || request.URL == nil || policy.Capability == "" {
		return nil, coregateway.ErrWorkloadDenied
	}
	if policy.RequireActor {
		return delegation.Verify(ctx, request, module.registry, module.verifier, policy.Capability,
			func(verified context.Context, _ session.Principal, pattern string) error {
				return module.policy.Authorize(verified, strings.Replace(pattern, "/restricted/", "/protected/", 1))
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

func (module *runtime) adaptIdentityProof(writer http.ResponseWriter, request *http.Request, policy platformbootstrap.RoutePolicy, ctx context.Context) bool {
	if policy.IdentityProofTarget == "" || request == nil {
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
	request.Header.Del(authconstants.IdentityProofHeader)
	request.Header.Del(authconstants.CookieHeader)
	request.Header.Del(authconstants.AuthorizationHeader)
	switch kind {
	case authconstants.ProofTargetCookie:
		cookieName := map[string]string{authconstants.ProofKindRefresh: session.RefreshCookie, authconstants.ProofKindReset: session.ResetCookie, authconstants.ProofKindSetup: session.SetupCookie}[value]
		if cookieName == "" {
			http.Error(writer, authconstants.InvalidProofCookieMessage, http.StatusForbidden)
			return false
		}
		request.AddCookie(&http.Cookie{Name: cookieName, Value: proof})
	case authconstants.ProofTargetBearer:
		if value != authconstants.ProofKindRecovery && value != authconstants.ProofKindInvitation {
			http.Error(writer, authconstants.InvalidProofSchemeMessage, http.StatusForbidden)
			return false
		}
		request.Header.Set(authconstants.AuthorizationHeader, value+authconstants.BearerSeparator+proof)
	default:
		http.Error(writer, authconstants.InvalidProofValueMessage, http.StatusForbidden)
		return false
	}
	return true
}

func (module *runtime) VerifyAccess(ctx context.Context, secret string) (session.Principal, error) {
	return module.verifier.VerifyAccess(ctx, secret)
}

func (module *runtime) AccountClient() accountclient.Client {
	return module.client
}

func (module *runtime) PermissionsClient() permissionclient.Client {
	return module.permissions
}

func (module *runtime) PermissionsRegistrar() permissionclient.Registrar {
	return module.registrar
}

func (module *runtime) Start(ctx context.Context) error {
	module.startOnce.Do(func() {
		module.startWorkers(ctx, module.invitationWorker)
		module.reconcileStop = StartTenantSessionReconciler(ctx, module.logger, module.db, module.tenantState)
	})
	return nil
}
func (module *runtime) Ready(context.Context) error { return nil }

func (module *runtime) Close(context.Context) error {
	if module.reconcileStop != nil {
		module.reconcileStop()
	}
	if utils.IsNotNull(module) && utils.IsNotNull(module.worker) {
		module.worker.Close()
	}
	return nil
}

func (module *runtime) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	return module.policy.Authorize(ctx, pattern)
}

func (module *runtime) VerifyDelegatedSession(ctx context.Context, sessionID string) (session.Principal, error) {
	return module.verifier.VerifyDelegatedSession(ctx, sessionID)
}
