package constants

const (
	MaxPayloadBytes      = 512 * 1024
	EnvelopeVersion      = 1
	InvalidEventCode     = "AUDIT_EVENT_INVALID"
	InvalidEventMessage  = "invalid or unscoped audit event"
	MaxTenantBytes       = 128
	MaxEventTypeBytes    = 128
	SourcePattern        = `^[a-z][a-z0-9_-]{0,79}$`
	ActivityTokenPattern = `^[A-Z][A-Z0-9_]{0,127}$`
	EventTypePattern     = `^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_]*)+\.v[1-9][0-9]*$`
)
