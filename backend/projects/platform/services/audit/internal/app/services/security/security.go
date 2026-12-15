package security

import (
	"context"
	"net/http"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type RouteVerifier interface {
	VerifyRouteWorkload(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error)
}
