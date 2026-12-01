package impl

import (
	protected "grovehub/services/identity/internal/app/controller/accountrole/protected"
	"grovehub/services/identity/internal/app/services/accountrole"
)

type Controller struct {
	service accountrole.Service
}

var _ protected.AccountRoleController = (*Controller)(nil)

func New(service accountrole.Service) protected.AccountRoleController {
	return &Controller{service: service}
}
