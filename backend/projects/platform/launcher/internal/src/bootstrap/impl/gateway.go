package impl

import (
	"net/http"

	"grovehub/launcher/internal/src/services/gateway"
	gatewayimpl "grovehub/launcher/internal/src/services/gateway/impl"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/services/registry/client/authorization"
)

func (b *builder) newGateway(mux *http.ServeMux, modules serviceModules, registry authorization.Verifier) gateway.Gateway {
	verifier := workload.NewRegistry(registry, modules.identity, modules.integration)
	return gatewayimpl.New(mux, modules.identity, verifier, b.config.AllowedOrigin, nil, modules.identity.RouteLimits())
}
