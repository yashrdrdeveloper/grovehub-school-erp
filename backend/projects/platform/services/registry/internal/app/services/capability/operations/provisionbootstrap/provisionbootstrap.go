package provisionbootstrap

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type ProvisionBootstrapOperation interface {
	ProvisionBootstrap(ctx context.Context, definitions []platformbootstrap.CapabilityDefinition) error
}
