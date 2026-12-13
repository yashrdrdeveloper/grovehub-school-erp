package record

import (
	"context"

	coreevents "grovehub/libs/core/events"
)

type Operation interface {
	Execute(context.Context, coreevents.AuditActivity) error
}
