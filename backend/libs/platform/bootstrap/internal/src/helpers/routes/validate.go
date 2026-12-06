package routes

import (
	"fmt"

	"grovehub/libs/platform/bootstrap/internal/src/constants"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
)

func Validate(routes contracts.Routes) error {
	seen := make(map[string]string, len(routes))
	for _, route := range routes {
		if route.Service == "" || route.Method == "" || route.Pattern == "" || route.Handler == nil {
			return contracts.ErrMissingRoute
		}
		if route.Access != constants.Public && route.Access != constants.Protected && route.Access != constants.Restricted {
			return fmt.Errorf("%w: invalid access %q for %s %s", contracts.ErrMissingRoute, route.Access, route.Method, route.Pattern)
		}
		if route.Exposure != constants.External && route.Exposure != constants.Internal {
			return fmt.Errorf("%w: invalid exposure %q for %s %s", contracts.ErrMissingRoute, route.Exposure, route.Method, route.Pattern)
		}
		if route.Access == constants.Restricted && route.Exposure != constants.Internal {
			return fmt.Errorf("%w: restricted route must be internal: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		key := route.Method + " " + route.Pattern
		if owner, exists := seen[key]; exists {
			return fmt.Errorf("%w: %s is registered by %s and %s", contracts.ErrDuplicateRoute, key, owner, route.Service)
		}
		seen[key] = route.Service
	}
	return nil
}
