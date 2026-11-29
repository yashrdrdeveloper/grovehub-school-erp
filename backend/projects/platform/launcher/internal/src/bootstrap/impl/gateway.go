package impl

import (
	"fmt"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway"
	gatewayimpl "grovehub/launcher/internal/src/services/gateway/impl"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/foundation"
	"grovehub/services/registry/client/authorization"
	"grovehub/libs/platform/session"
)

func (b *builder) newGateway(mux *http.ServeMux, modules serviceModules, tenantCheck session.TenantCheck, registry authorization.Verifier) (gateway.Gateway, error) {
	workloads, err := workload.NewPlatformWorkloads(b.config.Workload, modules.identity, modules.integration, tenantCheck)
	if err != nil {
		return nil, fmt.Errorf("initialize workload gateway: %w", err)
	}

	return gatewayimpl.New(mux, modules.identity, foundation.WithRegistry(registry, workloads), b.config.AllowedOrigin, nil, modules.identity.RouteLimits()), nil
}
