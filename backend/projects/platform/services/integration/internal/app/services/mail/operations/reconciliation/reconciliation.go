package reconciliation

import (
	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/internal/app/repository/maildelivery"
	"grovehub/services/integration/internal/app/transactions/snapshot"
)

const BatchSize = 256

type Operation interface {
	mail.Client
}

type ReceiptReader = maildelivery.ReceiptReader
type Snapshot = snapshot.ReadOnly
