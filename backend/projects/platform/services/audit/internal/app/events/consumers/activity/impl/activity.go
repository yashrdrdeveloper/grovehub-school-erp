package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	errorconstants "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/events/consumers/activity"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
)

type ActivityConsumer struct{ operation process.Operation }

var _ activity.Consumer = (*ActivityConsumer)(nil)

func New(operation process.Operation) activity.Consumer {
	return &ActivityConsumer{operation: operation}
}

func (consumer *ActivityConsumer) Process(ctx context.Context, eventType string, message messaging.Message) (string, error) {
	if utils.IsNull(consumer) || utils.IsNull(consumer.operation) {
		return events.Retry, coreerrors.NewError(errorconstants.Internal)
	}
	return consumer.operation.Process(ctx, eventType, message)
}
