package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/resource"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed/constants"
)

type Recorder struct{ operation changed.Operation }

var _ resource.Recorder = (*Recorder)(nil)

func New(operation changed.Operation) resource.Recorder { return &Recorder{operation: operation} }

func (recorder *Recorder) Record(ctx context.Context, request entity.ApprovalRequest, before, after approvaldto.ResourceSnapshot, at time.Time) error {
	if utils.IsNull(recorder) || utils.IsNull(recorder.operation) {
		return constants.ErrInvalid
	}
	return recorder.operation.Record(ctx, request, before, after, at)
}
