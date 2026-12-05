// Package audit defines Identity's sanitized generic audit event producer.
package audit

import (
	"context"

	coreevents "grovehub/libs/core/events"
)

type Producer interface {
	Record(context.Context, coreevents.AuditActivity) error
	Project(context.Context, string, []byte) error
}
