package flows

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/registry/internal/app/repository/capability"
)

type ProvisionBootstrap struct {
	Definitions []platformbootstrap.CapabilityDefinition
	Values      []capability.Registration
}
