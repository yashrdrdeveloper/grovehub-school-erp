package impl

import (
	"net/http"

	projectclient "grovehub/services/audit/client/projectactivity"
	receiptclient "grovehub/services/audit/client/receipt"
	projectclientimpl "grovehub/services/audit/internal/app/client/projectactivity/impl"
	receiptclientimpl "grovehub/services/audit/internal/app/client/receipt/impl"
	client "grovehub/services/audit/client/producer"
	clientimpl "grovehub/services/audit/internal/app/client/producer/impl"
	serviceimpl "grovehub/services/audit/internal/app/services/producer/impl"
	"grovehub/services/infrastructure/client/messaging"
)

func NewProducer(store messaging.EventStore) client.Client {
	return clientimpl.NewProducerClient(serviceimpl.New(store))
}

func NewReceiptClient(handler http.Handler) receiptclient.Client {
	return receiptclientimpl.New(handler)
}

func NewProjectActivityClient(handler http.Handler) projectclient.Client {
	return projectclientimpl.New(handler)
}
