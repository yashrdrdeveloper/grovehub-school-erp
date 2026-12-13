package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	producer "grovehub/services/identity/internal/app/events/producers/approval"
	"grovehub/services/identity/internal/app/events/producers/approval/operations/changed"
)

type Recorder struct{ operation changed.Operation }

var _ producer.Recorder = (*Recorder)(nil)

func New(operation changed.Operation) producer.Recorder { return &Recorder{operation: operation} }

func (recorder *Recorder) Record(ctx context.Context, action string, before *entity.ApprovalRequest, after entity.ApprovalRequest) error {
	if utils.IsNull(recorder) || utils.IsNull(recorder.operation) {
		return producer.ErrUnavailable
	}
	return recorder.operation.Record(ctx, action, before, after)
}
