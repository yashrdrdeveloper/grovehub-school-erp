package impl

import (
	"context"
	"net/http"
	"strings"
	"sync"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/audit/internal/app/accessor/identity"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/routes"
	"grovehub/services/audit/internal/app/services/monitoring"
)

type runtime struct {
	controllers   routes.Controllers
	monitor       monitoring.Monitor
	workers       []worker
	identity      identity.Accessor
	authorization authorization.Verifier
	stop          context.CancelFunc
	wait          sync.WaitGroup
	once          sync.Once
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) Routes() platformbootstrap.Routes {
	registered := routes.PlatformRoutes(module.controllers)
	aliases := make(platformbootstrap.Routes, 0, 1)
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = module.verifyRouteWorkload
		}
		if registered[index].Method != http.MethodPost || registered[index].Pattern != "/audit/protected/search" {
			continue
		}
		legacy := registered[index]
		legacy.Pattern = strings.Replace(legacy.Pattern, "/protected/", "/restricted/", 1)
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
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || module.authorization == nil ||
		policy.Capability != "audit.search" || policy.TargetScope != string(scope.Tenant) ||
		request.Method != http.MethodPost || request.Pattern != "POST /audit/restricted/search" ||
		request.URL.Path != "/audit/restricted/search" || request.URL.RawPath != "" ||
		request.URL.RawQuery != "" || request.URL.ForceQuery ||
		len(request.Header.Values("X-GH-Project-ID")) != 0 {
		return nil, coregateway.ErrWorkloadDenied
	}
	actors := module.identity.AccessVerifier()
	if actors == nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	return delegation.Verify(ctx, request, module.authorization, actors, policy.Capability, func(verified context.Context, actor session.Principal, _ string) error {
		if session.CheckTenantSession(verified, actor.TenantID, actor.SessionGeneration) != nil {
			return coregateway.ErrWorkloadDenied
		}
		return nil
	})
}

func (module *runtime) Start(ctx context.Context) error {
	module.startWorkers(ctx, module.workers...)
	return nil
}

func (module *runtime) Ready(context.Context) error {
	if !module.monitor.Ready() {
		return context.DeadlineExceeded
	}
	return nil
}

func (module *runtime) Close(context.Context) error {
	module.once.Do(func() {
		module.monitor.Close()
		if module.stop != nil {
			module.stop()
		}
		module.wait.Wait()
	})
	return nil
}
