package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata/operations/changed"
	"grovehub/services/identity/internal/app/repository/account"
)

type Recorder struct{ operation changed.Operation }

var _ accountmetadata.Recorder = (*Recorder)(nil)

func New(operation changed.Operation) accountmetadata.Recorder {
	return &Recorder{operation: operation}
}

func (recorder *Recorder) Record(ctx context.Context, before entity.Account, after entity.Account) error {
	if utils.IsNull(recorder) || utils.IsNull(recorder.operation) {
		return account.ErrConflict
	}
	return recorder.operation.Record(ctx, before, after)
}
