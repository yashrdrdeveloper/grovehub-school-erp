package capability

import (
	"context"
	"errors"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	dto "grovehub/services/registry/internal/app/dto/capability"
	"grovehub/services/registry/internal/app/services/capability/constants"
)

var (
	ErrInvalidRegistration = errors.New(constants.InvalidCapabilityRegistrationMessage)
	ErrRegistrationDenied  = errors.New(constants.CapabilityRegistrationDeniedMessage)
)

type Service interface {
	Register(context.Context, dto.RegisterInput) (int, error)
	ProvisionBootstrap(context.Context, []platformbootstrap.CapabilityDefinition) error
}
