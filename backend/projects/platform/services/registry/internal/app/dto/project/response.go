package project

import (
	"time"

	status "grovehub/services/registry/internal/app/constants/domain"
)

type Response struct {
	ProjectID string        `json:"projectId"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	Status    status.Status `json:"status"`
	Version   int64         `json:"version"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`
}
