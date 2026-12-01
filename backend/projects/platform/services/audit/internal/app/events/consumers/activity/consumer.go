package activity

import (
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/rejection"
)

type Consumer struct {
	*process.ProcessOperation
}

func New(repository activity.Repository, rejected rejection.Repository) *Consumer {
	return &Consumer{ProcessOperation: process.New(processimpl.New(repository, rejected))}
}
