package contracts

import (
	"time"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
)

type Config struct {
	Routes    platformbootstrap.Routes
	Sessions  session.AccessVerifier
	Authorize session.ProtectedRouteAuthorizer
	Origin    string
	Clock     func() time.Time
}
