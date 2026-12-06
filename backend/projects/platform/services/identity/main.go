// Package identity exposes the typed runtime bootstrap and owned identity clients.
package identity

import (
	"gorm.io/gorm"

	servicebootstrap "grovehub/services/identity/bootstrap"
	"grovehub/services/identity/client/invitation"
	"grovehub/services/identity/internal/app/bootstrap/impl"
)

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }

func NewInvitationDeliveryReader(db *gorm.DB) invitation.DeliveryReader {
	return impl.NewInvitationDeliveryReader(db)
}
