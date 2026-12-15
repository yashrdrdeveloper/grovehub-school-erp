package nats

import (
	"grovehub/services/infrastructure/internal/app/adapters/messaging/nats/impl"
)

// Adapter is the concrete NATS messaging implementation.
type Adapter = impl.Adapter

// New constructs a NATS adapter using the validated messaging configuration.
var New = impl.New
