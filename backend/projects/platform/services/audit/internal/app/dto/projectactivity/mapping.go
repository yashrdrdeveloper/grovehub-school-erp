package projectactivity

// EntityInput is assembled after workload authorization, never decoded from HTTP.
type EntityInput struct {
	ProjectID  string
	WorkloadID string
	Input      Input
}
