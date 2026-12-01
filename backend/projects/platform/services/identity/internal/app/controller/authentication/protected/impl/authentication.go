package impl

import (
	protected "grovehub/services/identity/internal/app/controller/authentication/protected"
	auth "grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
)

type Controller struct {
	cookies cookies.Manager
	service auth.Service
}

var _ protected.AuthenticationController = (*Controller)(nil)

func New(service auth.Service, manager cookies.Manager) protected.AuthenticationController {
	return &Controller{service: service, cookies: manager}
}
