package workload

import (
	"time"

	status "grovehub/services/registry/internal/app/constants/domain"
)

type Response struct {
	WorkloadID string        `json:"workloadId"`
	ProjectID  *string       `json:"projectId,omitempty"`
	Subject    string        `json:"subject"`
	Issuer     string        `json:"issuer"`
	Status     status.Status `json:"status"`
	Version    int64         `json:"version"`
	CreatedAt  time.Time     `json:"createdAt"`
	UpdatedAt  time.Time     `json:"updatedAt"`
}

type GrantResponse struct {
	GrantID string `json:"grantId"`
}
