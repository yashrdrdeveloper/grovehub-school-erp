package impl

import (
	"net/http"

	"grovehub/services/audit/client/receipt"
)

type receiptClient struct {
	handler http.Handler
}

func New(handler http.Handler) receipt.Client {
	return &receiptClient{handler: handler}
}
