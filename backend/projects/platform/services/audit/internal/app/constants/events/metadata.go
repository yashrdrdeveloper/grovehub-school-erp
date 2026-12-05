package events

import coreevents "grovehub/libs/core/events"

// Metadata keys are shared by publication and delivery verification.
const (
	EventIDMetadata       = coreevents.EventIDMetadata
	EventTypeMetadata     = coreevents.EventTypeMetadata
	ProjectIDMetadata     = coreevents.ProjectIDMetadata
	TenantIDMetadata      = coreevents.TenantIDMetadata
	SourceMetadata        = coreevents.SourceMetadata
	ScopeLevelMetadata    = coreevents.ScopeLevelMetadata
	CorrelationIDMetadata = coreevents.CorrelationIDMetadata
	CausationIDMetadata   = coreevents.CausationIDMetadata
)
