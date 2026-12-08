package connection

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/integration/internal/app/dto/connection"
)

// PairInput combines trusted tenant scope with a resource identifier at the
// Integration service boundary.
type PairInput struct {
	TenantID   string
	ResourceID string
}

type CreateInput struct {
	TenantID string
	Request  dto.CreateConnection
}

// ConnectionValidator validates immutable request IDs and creation input.
type ConnectionValidator interface {
	CreateRules() coreannotation.ValidationRules[CreateInput]
	PairRules() coreannotation.ValidationRules[PairInput]
}
