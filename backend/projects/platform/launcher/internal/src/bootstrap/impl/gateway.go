package impl

import (
	"context"
	"fmt"
	"net/http"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/config"
	"grovehub/launcher/internal/src/services"
	serviceconfigurationimpl "grovehub/launcher/internal/src/services/serviceconfiguration/impl"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformgateway "grovehub/libs/platform/gateway"
)

func composeGateway(cfg config.Config, modules serviceModules, platformRoutes platformbootstrap.Routes, configurations []services.Configuration) (http.Handler, error) {
	configurationService := serviceconfigurationimpl.New(configurations, modules.registry.Authorization())
	configurationRoutes := configurationService.Routes()
	for index := range configurationRoutes {
		if configurationRoutes[index].Policy.RequireWorkload {
			configurationRoutes[index].WorkloadVerifier = func(ctx context.Context, request *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
				return configurationService.VerifyWorkload(ctx, request)
			}
		}
	}
	platformRoutes = append(platformRoutes, configurationRoutes...)
	gateway, err := platformgateway.New(platformgateway.Config{
		Routes: platformRoutes, Sessions: modules.identity, Authorize: modules.identity,
		Origin: cfg.AllowedOrigin,
	})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.BuildGatewayError, err)
	}

	return gateway, nil
}
