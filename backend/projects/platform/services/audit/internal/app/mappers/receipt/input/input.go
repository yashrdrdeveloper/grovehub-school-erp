package input

import dto "grovehub/services/audit/internal/app/dto/receipt"

// EntityInput combines verified project/tenant/workload scope with the
// validated mutation body.
type EntityInput struct {
	ProjectID  string
	TenantID   string
	WorkloadID string
	Input      dto.Input
}
