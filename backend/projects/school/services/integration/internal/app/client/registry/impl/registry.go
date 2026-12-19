package impl

import (
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/registry"
)

type registryClient struct{ handler http.Handler }

var _ registry.Client = (*registryClient)(nil)

func New(handler http.Handler) registry.Client { return &registryClient{handler: handler} }
