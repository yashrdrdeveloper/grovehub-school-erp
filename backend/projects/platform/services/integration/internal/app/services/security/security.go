// Package security defines Integration's workload verification boundary.
package security

import (
	"context"
	"net/http"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type RouteVerifier interface {
	VerifyWorkload(context.Context, *http.Request) (context.Context, error)
	VerifyRouteWorkload(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error)
}
