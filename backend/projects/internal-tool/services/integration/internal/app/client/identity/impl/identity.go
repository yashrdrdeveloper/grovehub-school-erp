package impl

import (
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/client/identity"
)

type identityClient struct{ handler http.Handler }

var _ identity.Client = (*identityClient)(nil)

func New(handler http.Handler) identity.Client { return &identityClient{handler: handler} }
