package impl

import (
	"grovehub/services/integration/internal/app/repository/maildelivery"
	"grovehub/services/integration/internal/app/services/mail"
	"grovehub/services/integration/internal/app/services/mail/operations/reconciliation"
	reconciliationimpl "grovehub/services/integration/internal/app/services/mail/operations/reconciliation/impl"
	mailvalidator "grovehub/services/integration/internal/app/validators/mailreconciliation"
)

func New(receipts maildelivery.ReceiptReader, snapshot reconciliation.Snapshot, validator mailvalidator.Validator) mail.Service {
	return reconciliationimpl.New(receipts, snapshot, validator)
}
