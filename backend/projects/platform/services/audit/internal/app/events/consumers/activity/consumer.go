package activity

import (
	"context"

	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/rejection"
	"grovehub/services/infrastructure/client/messaging"
)

type Consumer struct {
	*process.ProcessOperation
}

func New(repository activity.Repository, rejected rejection.Repository) *Consumer {
	return &Consumer{ProcessOperation: process.New(processimpl.New(repository, rejected))}
}

func (consumer *Consumer) Handle(ctx context.Context, eventType string, message messaging.Message) error {
	_, err := consumer.Process(ctx, eventType, message)
	return err
}
