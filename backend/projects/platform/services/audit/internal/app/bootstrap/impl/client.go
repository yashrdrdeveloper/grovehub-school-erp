package impl

import (
	"net/http"

	"grovehub/services/audit/client"
	"grovehub/services/audit/client/producer"
	"grovehub/services/audit/client/projectactivity"
	"grovehub/services/audit/client/receipt"
	producerimpl "grovehub/services/audit/internal/app/client/producer/impl"
	projectclientimpl "grovehub/services/audit/internal/app/client/projectactivity/impl"
	receiptclientimpl "grovehub/services/audit/internal/app/client/receipt/impl"
	serviceimpl "grovehub/services/audit/internal/app/services/producer/impl"
	"grovehub/services/infrastructure/client/messaging"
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

// NewProducer is the trusted in-process publication entrypoint; the service
// constructor binds the store to the owning policy before exposing its client.
func NewProducer(store messaging.EventStore, policy producer.Policy) producer.Client {
	return producerimpl.NewProducerClient(serviceimpl.New(store, policy))
}
