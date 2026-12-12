package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	inframessaging "grovehub/services/infrastructure/client/messaging"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	publish "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish"
	"grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/strategies"
)

type PublishOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) publish.PublishOperation {
	return &PublishOperation{strategy: strategy}
}
func (operation *PublishOperation) Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	return operation.strategy.Publish(ctx, topic, payload, metadata)
}
func (operation *PublishOperation) PublishWithOptions(ctx context.Context, topic string, payload []byte, metadata map[string]string, options inframessaging.PublishOptions) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	return operation.strategy.PublishWithOptions(ctx, topic, payload, metadata, options)
}
