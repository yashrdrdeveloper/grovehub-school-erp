package impl

import (
	public "grovehub/services/identity/internal/app/controller/activation/public"
	account "grovehub/services/identity/internal/app/services/account"
	"grovehub/services/identity/internal/app/transport/cookies"
)

type Controller struct {
	cookies cookies.Manager
	service account.Service
}

var _ public.ActivationController = (*Controller)(nil)

func New(service account.Service, manager cookies.Manager) public.ActivationController {
	return &Controller{service: service, cookies: manager}
}
