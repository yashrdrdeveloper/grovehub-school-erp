package impl

import (
	"gorm.io/gorm"
	mailclient "grovehub/services/integration/client/mail"
	mailclientimpl "grovehub/services/integration/internal/app/client/mail/impl"
	maildeliveryimpl "grovehub/services/integration/internal/app/repository/maildelivery/impl"
	mailservice "grovehub/services/integration/internal/app/services/mail/impl"
	snapshotimpl "grovehub/services/integration/internal/app/services/mail/operations/reconciliation/snapshot/impl"
	mailvalidatorimpl "grovehub/services/integration/internal/app/validators/mailreconciliation/impl"
)

func NewMailClient(db *gorm.DB) mailclient.Client {
	service := mailservice.New(maildeliveryimpl.NewReceiptReader(db), snapshotimpl.New(db), mailvalidatorimpl.NewMailReconciliationValidator())
	return mailclientimpl.NewMailClient(service)
}
