package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	producer "grovehub/services/integration/internal/app/events/producers/connection"
	activity "grovehub/services/integration/internal/app/events/producers/connection/operations/activity"
	mailbox "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox"
)

type ConnectionProducer struct {
	mailbox  mailbox.Operation
	activity activity.Operation
}

var _ producer.Producer = (*ConnectionProducer)(nil)

func New(mailboxOperation mailbox.Operation, activityOperation activity.Operation) producer.Producer {
	return &ConnectionProducer{mailbox: mailboxOperation, activity: activityOperation}
}

func (producer *ConnectionProducer) PublishChanged(ctx context.Context, payload connectiondto.MailboxChanged) error {
	if utils.IsNull(producer) || utils.IsNull(producer.mailbox) {
		return errors.New(errorconstants.IntegrationMailboxPublisherIsUnavailableMessage)
	}
	return producer.mailbox.Publish(ctx, payload)
}

func (producer *ConnectionProducer) RecordActivity(ctx context.Context, connection entity.Connection, operation string, at time.Time) error {
	if utils.IsNull(producer) || utils.IsNull(producer.activity) {
		return errors.New(errorconstants.IntegrationEventStoreIsRequiredMessage)
	}
	return producer.activity.Record(ctx, connection, operation, at)
}
