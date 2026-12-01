package impl

import (
	public "grovehub/services/identity/internal/app/controller/authentication/public"
	auth "grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
)

type Controller struct {
	cookies cookies.Manager
	service auth.Service
}

var _ public.AuthenticationController = (*Controller)(nil)

func New(service auth.Service, manager cookies.Manager) public.AuthenticationController {
	return &Controller{service: service, cookies: manager}
}
