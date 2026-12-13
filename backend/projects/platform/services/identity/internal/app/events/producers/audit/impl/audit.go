package impl

import (
	"context"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/events/producers/audit"
	"grovehub/services/identity/internal/app/events/producers/audit/operations/project"
	"grovehub/services/identity/internal/app/events/producers/audit/operations/record"
)

type producer struct {
	record  record.Operation
	project project.Operation
}

var _ audit.Producer = (*producer)(nil)

func New(recordOperation record.Operation, projectOperation project.Operation) audit.Producer {
	return &producer{record: recordOperation, project: projectOperation}
}

func (producer *producer) Record(ctx context.Context, activity coreevents.AuditActivity) error {
	if producer == nil || utils.IsNull(producer.record) {
		return audit.ErrUnavailable
	}
	return producer.record.Execute(ctx, activity)
}

func (producer *producer) Project(ctx context.Context, eventType string, payload []byte) error {
	if producer == nil || utils.IsNull(producer.project) {
		return audit.ErrUnavailable
	}
	return producer.project.Execute(ctx, eventType, payload)
}
