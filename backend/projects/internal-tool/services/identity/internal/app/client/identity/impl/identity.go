package impl

import (
	"net/http"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/client/identity"
)

type internalToolIdentityClient struct{ handler http.Handler }

var _ identityclient.Client = (*internalToolIdentityClient)(nil)

func New(handler http.Handler) identityclient.Client { return &internalToolIdentityClient{handler: handler} }
