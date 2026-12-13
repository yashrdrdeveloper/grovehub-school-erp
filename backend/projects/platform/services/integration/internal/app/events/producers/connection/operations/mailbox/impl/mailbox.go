package impl

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/accessor/infrastructure"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	mailbox "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox"
	"grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox/strategies"
)

type operation struct {
	strategy  strategies.ChangedStrategy
	publisher infrastructure.Publisher
}

var _ mailbox.Operation = (*operation)(nil)

func New(strategy strategies.ChangedStrategy, publisher infrastructure.Publisher) mailbox.Operation {
	return &operation{strategy: strategy, publisher: publisher}
}

func (operation *operation) Publish(ctx context.Context, payload connectiondto.MailboxChanged) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) || utils.IsNull(operation.publisher) {
		return errors.New(errorconstants.IntegrationMailboxPublisherIsUnavailableMessage)
	}
	topic, data, metadata, err := operation.strategy.Build(ctx, payload)
	if err != nil {
		return err
	}
	return operation.publisher.Publish(ctx, topic, data, metadata)
}
