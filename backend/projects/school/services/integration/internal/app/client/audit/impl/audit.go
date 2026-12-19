package impl

import (
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/audit"
)

type auditClient struct{ handler http.Handler }

var _ audit.Client = (*auditClient)(nil)

func New(handler http.Handler) audit.Client { return &auditClient{handler: handler} }
