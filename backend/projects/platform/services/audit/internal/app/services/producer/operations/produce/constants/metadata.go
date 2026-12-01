package constants

import "grovehub/services/audit/internal/app/constants/events"

const (
	EventID       = "event-id"
	EventType     = events.EventTypeMetadata
	ProjectID     = "project-id"
	TenantID      = "tenant-id"
	Source        = "source"
	CorrelationID = "correlation-id"
	CausationID   = "causation-id"
)
