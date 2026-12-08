package tenant

import (
	"time"

	status "grovehub/services/registry/internal/app/constants/domain"
)

type Response struct {
	ProjectID         string        `json:"projectId"`
	TenantID          string        `json:"tenantId"`
	ExternalReference string        `json:"externalReference"`
	SessionGeneration int64         `json:"sessionGeneration"`
	Status            status.Status `json:"status"`
	Version           int64         `json:"version"`
	CreatedAt         time.Time     `json:"createdAt"`
	UpdatedAt         time.Time     `json:"updatedAt"`
}
