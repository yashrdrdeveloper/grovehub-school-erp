package events

// Metadata keys are shared by publication and delivery verification.
const (
	EventIDMetadata       = "event-id"
	ProjectIDMetadata     = "project-id"
	TenantIDMetadata      = "tenant-id"
	SourceMetadata        = "source"
	ScopeLevelMetadata    = "scope-level"
	CorrelationIDMetadata = "correlation-id"
	CausationIDMetadata   = "causation-id"
)
