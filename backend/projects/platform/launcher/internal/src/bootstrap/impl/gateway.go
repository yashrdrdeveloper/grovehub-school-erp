package impl

import (
	"fmt"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway"
	gatewayimpl "grovehub/launcher/internal/src/services/gateway/impl"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/libs/platform/session"
)

func (b *builder) newGateway(mux *http.ServeMux, modules serviceModules, tenantCheck session.TenantCheck) (gateway.Gateway, error) {
	workloads, err := workload.NewPlatformWorkloads(b.config.Workload, modules.identity, modules.integration, tenantCheck)
	if err != nil {
		return nil, fmt.Errorf("initialize workload gateway: %w", err)
	}

	return gatewayimpl.New(mux, modules.identity, workloads, b.config.AllowedOrigin, nil, modules.identity.RouteLimits()), nil
}
