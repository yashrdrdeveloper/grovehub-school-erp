package impl

import (
	"net/http"

	"grovehub/services/audit/client"
	"grovehub/services/audit/client/projectactivity"
	"grovehub/services/audit/client/receipt"
	projectclientimpl "grovehub/services/audit/internal/app/client/projectactivity/impl"
	receiptclientimpl "grovehub/services/audit/internal/app/client/receipt/impl"
)

type httpClient struct {
	projectActivity projectactivity.Client
	receipt         receipt.Client
}

var _ client.Client = (*httpClient)(nil)

func NewClient(handler http.Handler) client.Client {
	return &httpClient{
		projectActivity: projectclientimpl.NewProjectActivityClient(handler),
		receipt:         receiptclientimpl.NewReceiptClient(handler),
	}
}

func (c *httpClient) ProjectActivity() projectactivity.Client {
	return c.projectActivity
}

func (c *httpClient) Receipt() receipt.Client {
	return c.receipt
}
