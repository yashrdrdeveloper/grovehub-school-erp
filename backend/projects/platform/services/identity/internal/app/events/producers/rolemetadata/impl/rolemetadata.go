package impl

import (
	"context"

	"grovehub/libs/core/utils"
	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed/constants"
)

type Recorder struct{ operation changed.Operation }

var _ rolemetadata.Recorder = (*Recorder)(nil)

func New(operation changed.Operation) rolemetadata.Recorder { return &Recorder{operation: operation} }

func (recorder *Recorder) Record(ctx context.Context, before *approvaldto.ResourceSnapshot, after approvaldto.ResourceSnapshot) error {
	if utils.IsNull(recorder) || utils.IsNull(recorder.operation) {
		return constants.ErrInvalid
	}
	return recorder.operation.Record(ctx, before, after)
}
