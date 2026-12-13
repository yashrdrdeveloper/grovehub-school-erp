package impl

import (
	"net/http"

	person "grovehub/services/foundation/internal/app/client/person"
)

// personClient dispatches annotated requests through the owning controller's
// HTTP route pipeline in-process. No TCP connection or service proxy is used.
type personClient struct {
	handler http.Handler
}

var _ person.Client = (*personClient)(nil)

func NewPersonClient(handler http.Handler) person.Client {
	return &personClient{handler: handler}
}
