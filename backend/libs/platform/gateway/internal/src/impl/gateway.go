package impl

import (
	"fmt"
	"net/http"

	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/internal/src/constants"
	"grovehub/libs/platform/gateway/internal/src/contracts"
	"grovehub/libs/platform/gateway/internal/src/middleware/ratelimit"
	"grovehub/libs/platform/gateway/internal/src/operations/execution"
	"grovehub/libs/platform/gateway/internal/src/operations/registration"
)

type Gateway struct {
	external *http.ServeMux
	internal *http.ServeMux
	combined *http.ServeMux
}

func New(config contracts.Config) (*Gateway, error) {
	if err := platformbootstrap.ValidateRoutes(config.Routes); err != nil {
		return nil, err
	}
	if !execution.ValidConfiguredOrigin(config.Origin) {
		return nil, fmt.Errorf("invalid configured Gateway origin")
	}
	protected, authorized := false, false
	for _, route := range config.Routes {
		if route.Access == platformbootstrap.Protected {
			protected = true
			if config.Sessions == nil && route.ExternalSessionVerifier == nil {
				return nil, fmt.Errorf("protected route requires a session verifier")
			}
		}
		authorized = authorized || route.Policy.RequireAuthorization
	}
	if protected && utils.IsNull(config.Sessions) {
		allRoutesVerifiedExternally := true
		for _, route := range config.Routes {
			if route.Access == platformbootstrap.Protected && route.ExternalSessionVerifier == nil {
				allRoutesVerifiedExternally = false
				break
			}
		}
		if allRoutesVerifiedExternally {
			protected = false
		}
	}
	if protected && utils.IsNull(config.Sessions) {
		return nil, fmt.Errorf("protected routes require a session verifier")
	}
	if authorized && utils.IsNull(config.Authorize) {
		return nil, fmt.Errorf("authorized routes require an authorizer")
	}
	limits := ratelimit.New(constants.DefaultRateLimitSlots, constants.RateLimitWindow, config.Clock)
	external, internal, combined, err := registration.Build(config.Routes, func(route platformbootstrap.Route) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			execution.Serve(writer, request, route, config, limits)
		})
	})
	if err != nil {
		return nil, err
	}
	return &Gateway{external: external, internal: internal, combined: combined}, nil
}

func (g *Gateway) External() http.Handler { return g.external }
func (g *Gateway) Internal() http.Handler { return g.internal }

// ServeHTTP is the private-listener dispatcher. The combined ServeMux preserves
// Go's most-specific pattern selection across exposure tiers. Deployment keeps
// Platform bound to loopback; proxies enforce the network exposure boundary.
func (g *Gateway) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	g.combined.ServeHTTP(writer, request)
}

var _ http.Handler = (*Gateway)(nil)
