// Package audit defines Identity's sanitized generic audit event producer.
package audit

import (
	"context"
	"errors"

	coreevents "grovehub/libs/core/events"
)

var ErrUnavailable = errors.New("Identity event outbox unavailable")

type Producer interface {
	Record(context.Context, coreevents.AuditActivity) error
	Project(context.Context, string, []byte) error
}
