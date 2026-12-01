package impl

import (
	"gorm.io/gorm"

	"grovehub/services/identity/client/invitation"
	clientimpl "grovehub/services/identity/internal/app/client/invitation/impl"
	repository "grovehub/services/identity/internal/app/repository/invitation/impl"
)

func NewInvitationDeliveryReader(db *gorm.DB) invitation.DeliveryReader {
	return clientimpl.NewInvitationClient(repository.NewDeliveryReader(db))
}
