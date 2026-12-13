package impl

import (
	"net/http"

	"grovehub/services/registry/internal/app/client/capability"
)

type capabilityClient struct{ handler http.Handler }

func NewCapabilityClient(handler http.Handler) capability.Client {
	return &capabilityClient{handler: handler}
}
