package contracts

import (
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/authorization"
)

// RestrictedPolicy is selected by the resource controller, never by request data.
// It keeps transport limits, error definitions and authorization explicit.
type RestrictedPolicy struct {
	Route        authorization.RoutePolicy
	Timeout      time.Duration
	MaxBodyBytes int64
	Invalid      coreerrors.Definition
	Fallback     coreerrors.Definition
}
