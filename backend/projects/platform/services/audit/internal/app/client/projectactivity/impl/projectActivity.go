package impl

import (
	"net/http"

	"grovehub/services/audit/client/projectactivity"
)

type projectActivityClient struct {
	handler http.Handler
}

func New(handler http.Handler) projectactivity.Client {
	return &projectActivityClient{handler: handler}
}
