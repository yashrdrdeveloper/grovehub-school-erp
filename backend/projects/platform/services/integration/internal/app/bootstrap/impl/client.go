package impl

import (
	integrationclient "grovehub/services/integration/client/connection"
	mailclient "grovehub/services/integration/client/mail"
	clientimpl "grovehub/services/integration/internal/app/client/connection/impl"
	mailclientimpl "grovehub/services/integration/internal/app/client/mail/impl"
	mailcontroller "grovehub/services/integration/internal/app/controller/mail/restricted"
	mailcontrollerimpl "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
	maildeliveryimpl "grovehub/services/integration/internal/app/repository/maildelivery/impl"
	connections "grovehub/services/integration/internal/app/services/connection"
	mailservice "grovehub/services/integration/internal/app/services/mail/impl"
	providers "grovehub/services/integration/internal/app/services/provider"
	snapshotimpl "grovehub/services/integration/internal/app/transactions/snapshot/impl"
	mailvalidatorimpl "grovehub/services/integration/internal/app/validators/mailreconciliation/impl"

	"gorm.io/gorm"
)

func (b *composition) newClient(connectionsService connections.ConnectionService, providersService providers.ProviderService) integrationclient.Client {
	return clientimpl.NewConnectionClient(connectionsService, providersService)
}

func NewMailClient(db *gorm.DB) mailclient.Client {
	service := mailservice.New(maildeliveryimpl.NewReceiptReader(db), snapshotimpl.New(db), mailvalidatorimpl.NewMailReconciliationValidator())
	return mailclientimpl.NewMailClient(service)
}

func newMailController(client mailclient.Client) mailcontroller.MailReconciliationController {
	return mailcontrollerimpl.New(client)
}
