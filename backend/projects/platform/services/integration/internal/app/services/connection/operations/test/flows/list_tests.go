package flows

import "grovehub/services/integration/internal/app/entity"

type ListTests struct {
	TenantID string
	ID       string
	Tests    []entity.ConnectionTest
}
