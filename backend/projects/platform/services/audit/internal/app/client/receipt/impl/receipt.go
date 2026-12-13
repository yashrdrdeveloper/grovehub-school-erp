package impl

import (
	"net/http"

	"grovehub/services/audit/internal/app/client/receipt"
)

// receiptClient dispatches through the generated restricted HTTP routes.
type receiptClient struct {
	handler http.Handler
}

var _ receipt.Client = (*receiptClient)(nil)

func NewReceiptClient(handler http.Handler) receipt.Client {
	return &receiptClient{handler: handler}
}
