package impl

import (
	"net/http"

	"grovehub/services/audit/internal/app/client/projectactivity"
)

// projectActivityClient uses generated RequestLine methods and the supplied
// authenticated HTTP handler, never direct service delegation.
type projectActivityClient struct {
	handler http.Handler
}

var _ projectactivity.Client = (*projectActivityClient)(nil)

func NewProjectActivityClient(handler http.Handler) projectactivity.Client {
	return &projectActivityClient{handler: handler}
}
