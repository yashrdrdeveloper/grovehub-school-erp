package helpers

import (
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/middleware/constants"
)

func Route(request *http.Request, status int) string {
	route := strings.TrimPrefix(request.Pattern, request.Method+constants.RoutePatternSeparator)
	if route == "" {
		route = constants.UnmatchedRouteLabel
	}

	if route == "/" && request.URL.Path != "/" && status == http.StatusNotFound {
		route = constants.UnmatchedRouteLabel
	}

	return route
}
