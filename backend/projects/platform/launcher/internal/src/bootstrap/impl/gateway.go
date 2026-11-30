package impl

import (
	"fmt"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway"
	gatewayimpl "grovehub/launcher/internal/src/services/gateway/impl"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/foundation"
	identitystrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

func (b *builder) newGateway(mux *http.ServeMux, modules serviceModules, tenantCheck session.TenantCheck, registry authorization.Verifier) (gateway.Gateway, error) {
	workloads, err := workload.NewPlatformWorkloads(b.config.Workload, modules.identity, modules.integration, tenantCheck)
	if err != nil {
		return nil, fmt.Errorf("initialize workload gateway: %w", err)
	}

	identitystrategy.RegisterSessionResolution(mux, modules.identity)
	return gatewayimpl.New(mux, modules.identity, foundation.WithRegistry(registry, identitystrategy.WithSessionResolution(registry, workloads)), b.config.AllowedOrigin, nil, modules.identity.RouteLimits()), nil
}
