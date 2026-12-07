package constants

// EventID is the metadata key carrying the event's stable identifier.
const EventID = "event-id"

// ProjectID, TenantID, and ScopeLevel identify the event's durable owner.
const (
	ProjectID  = "project-id"
	TenantID   = "tenant-id"
	ScopeLevel = "scope-level"
)

// ProducerSource is reserved for Infrastructure-owned publication provenance.
const ProducerSource = "producer-source"
