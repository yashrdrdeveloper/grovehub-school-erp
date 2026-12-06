// Package bootstrap exposes the typed runtime composition contract for identity.
package bootstrap

import (
	"gorm.io/gorm"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/identity/client/invitation"
	internalbootstrap "grovehub/services/identity/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/identity/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

// InvitationDeliveryReader is the temporary Integration reconciliation port.
// TODO(communication-service): remove when Integration consumes that client.
func InvitationDeliveryReader(db *gorm.DB) invitation.DeliveryReader {
	return bootstrapimpl.NewInvitationDeliveryReader(db)
}

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }
