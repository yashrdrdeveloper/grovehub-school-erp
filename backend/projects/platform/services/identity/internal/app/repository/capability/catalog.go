package capability

import (
	"context"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type Entry struct {
	Name      string
	ProjectID string
	Code      authconstants.PermissionCode
	Feature   authconstants.FeatureCode
}

type Reader interface {
	Available(ctx context.Context, tenantID string) ([]Entry, error)
}
