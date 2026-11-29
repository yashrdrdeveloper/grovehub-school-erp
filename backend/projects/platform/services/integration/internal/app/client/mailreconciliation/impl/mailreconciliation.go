package impl

import (
	"net/http"

	"grovehub/services/integration/client/mailreconciliation"
)

type reconciliationClient struct {
	handler http.Handler
}

func New(handler http.Handler) mailreconciliation.Client {
	return &reconciliationClient{handler: handler}
}
