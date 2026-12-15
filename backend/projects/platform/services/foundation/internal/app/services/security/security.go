package security

import (
	"context"
	"net/http"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type WorkloadVerifier interface {
	VerifyWorkload(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error)
}
