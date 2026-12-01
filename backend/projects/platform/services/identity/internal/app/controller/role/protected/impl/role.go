package impl

import (
	protected "grovehub/services/identity/internal/app/controller/role/protected"
	"grovehub/services/identity/internal/app/services/role"
)

type Controller struct {
	service role.Service
}

var _ protected.RoleController = (*Controller)(nil)

func New(service role.Service) protected.RoleController {
	return &Controller{service: service}
}
