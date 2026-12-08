package input

import dto "grovehub/services/audit/internal/app/dto/projectactivity"

// EntityInput combines verified workload scope with the validated write body.
type EntityInput struct {
	ProjectID  string
	WorkloadID string
	Input      dto.Input
}
