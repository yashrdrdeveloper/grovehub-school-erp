package tenant

import status "grovehub/services/registry/internal/app/constants/domain"

type CreateInput struct {
	ExternalReference string `json:"externalReference"`
}

type StatusInput struct {
	ExpectedVersion int64         `json:"expectedVersion"`
	Status          status.Status `json:"status"`
}
