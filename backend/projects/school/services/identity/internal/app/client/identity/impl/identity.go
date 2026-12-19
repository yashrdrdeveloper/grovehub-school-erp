package impl

import (
	"net/http"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/client/identity"
)

type schoolIdentityClient struct{ handler http.Handler }

var _ identityclient.Client = (*schoolIdentityClient)(nil)

func New(handler http.Handler) identityclient.Client { return &schoolIdentityClient{handler: handler} }
