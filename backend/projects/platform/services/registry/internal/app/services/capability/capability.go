package capability

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	dto "grovehub/services/registry/internal/app/dto/capability"
)

type Service interface {
	Register(context.Context, dto.RegisterInput) (int, error)
	ProvisionBootstrap(context.Context, []platformbootstrap.CapabilityDefinition) error
}
