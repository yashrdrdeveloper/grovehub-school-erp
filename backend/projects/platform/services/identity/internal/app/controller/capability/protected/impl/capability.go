package impl

import (
	protected "grovehub/services/identity/internal/app/controller/capability/protected"
	"grovehub/services/identity/internal/app/services/capability"
)

type Controller struct {
	service capability.Service
}

var _ protected.CapabilityController = (*Controller)(nil)

func New(service capability.Service) protected.CapabilityController {
	return &Controller{service: service}
}
