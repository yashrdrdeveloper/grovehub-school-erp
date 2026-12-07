// Package integration exposes the typed Integration dependency used by
// Identity's invitation reconciliation operator.
package integration

import mailclient "grovehub/services/integration/client/mail"

// MailClient and its request/response types are aliases to Integration's
// public contracts; Identity owns the reconciliation decision.
type (
	MailClient    = mailclient.Client
	SearchRequest = mailclient.SearchRequest
	Receipt       = mailclient.Receipt
	ReceiptReport = mailclient.Report
)

const (
	ReceiptStateDispatching = mailclient.ReceiptStateDispatching
	ReceiptStateAccepted    = mailclient.ReceiptStateAccepted
	MinimumReceiptPageSize  = mailclient.MinimumReceiptPageSize
	MaximumReceiptPageSize  = mailclient.MaximumReceiptPageSize
)
