package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"

	client "grovehub/services/infrastructure/client/messaging"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/helpers"
	publishstrategies "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/strategies"
	providerstrategies "grovehub/services/infrastructure/internal/app/services/messaging/strategies"
)

// @Strategy
type publishStrategy struct {
	provider providerstrategies.Strategy
	store    client.EventStore
}

var _ publishstrategies.Strategy = (*publishStrategy)(nil)

func New(provider providerstrategies.Strategy, store client.EventStore) publishstrategies.Strategy {
	return &publishStrategy{provider: provider, store: store}
}
func (strategy *publishStrategy) Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error {
	if utils.IsNull(strategy) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	event, err := helpers.Authorize(ctx, topic, payload, metadata)
	if err != nil {
		return err
	}
	if utils.IsNull(strategy.provider) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	if err := strategy.provider.Publish(ctx, event.Topic, event.Payload, event.Metadata); err != nil {
		return coreerrors.Wrap(errorcode.MessagingPublishFailed, err)
	}
	return nil
}
func (strategy *publishStrategy) PublishWithOptions(ctx context.Context, topic string, payload []byte, metadata map[string]string, options client.PublishOptions) error {
	if utils.IsNull(strategy) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	if !options.Persist {
		return strategy.Publish(ctx, topic, payload, metadata)
	}
	if utils.IsNull(strategy.store) {
		return errorcode.ErrInvalidStore
	}
	// The EventStore uses the business UnitOfWork transaction bound to ctx.
	event, err := helpers.Authorize(ctx, topic, payload, metadata)
	if err != nil {
		return err
	}
	return strategy.store.Enqueue(ctx, event)
}
