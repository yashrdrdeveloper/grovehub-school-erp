package receipt

// EntityInput contains verified scope and validated mutation details.
type EntityInput struct {
	ProjectID  string
	TenantID   string
	WorkloadID string
	Input      Input
}
