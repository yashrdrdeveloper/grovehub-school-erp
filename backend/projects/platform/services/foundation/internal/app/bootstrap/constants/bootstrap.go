package constants

import "time"

const (
	ServiceName        = "foundation"
	RegisteredMessage  = "foundation service registered"
	ServiceLogKey      = "service"
	ServiceKeyLogKey   = "serviceKey"
	SchemaCheckTimeout = 5 * time.Second
)

type SchemaCheckType string

const (
	PersonSchema  SchemaCheckType = "person"
	ContactSchema SchemaCheckType = "contact"
)
