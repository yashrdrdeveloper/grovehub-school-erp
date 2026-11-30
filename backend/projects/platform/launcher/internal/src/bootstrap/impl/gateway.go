package impl

import (
	"fmt"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway"
	gatewayimpl "grovehub/launcher/internal/src/services/gateway/impl"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	auditstrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/audit"
	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/foundation"
	identitystrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	integrationstrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

func (b *builder) newGateway(mux *http.ServeMux, modules serviceModules, tenantCheck session.TenantCheck, registry authorization.Verifier) (gateway.Gateway, error) {
	workloads, err := workload.NewPlatformWorkloads(b.config.Workload, modules.identity, modules.integration, tenantCheck)
	if err != nil {
		return nil, fmt.Errorf("initialize workload gateway: %w", err)
	}

	return gatewayimpl.New(mux, modules.identity, foundation.WithRegistry(registry, identitystrategy.WithRegistry(registry, modules.identity, integrationstrategy.WithRegistry(registry, modules.identity, auditstrategy.WithRegistry(registry, modules.identity, workloads)))), b.config.AllowedOrigin, nil, modules.identity.RouteLimits()), nil
}
