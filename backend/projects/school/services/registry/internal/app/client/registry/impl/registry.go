package impl

import (
	"net/http"

	registryclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/client/registry"
)

type schoolRegistryClient struct{ handler http.Handler }

var _ registryclient.Client = (*schoolRegistryClient)(nil)

func New(handler http.Handler) registryclient.Client { return &schoolRegistryClient{handler: handler} }
