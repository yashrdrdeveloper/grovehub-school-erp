package impl

import (
	"net/http"

	"grovehub/services/registry/client/capability"
)

type capabilityClient struct{ handler http.Handler }

func NewCapabilityClient(handler http.Handler) capability.Client {
	return &capabilityClient{handler: handler}
}
