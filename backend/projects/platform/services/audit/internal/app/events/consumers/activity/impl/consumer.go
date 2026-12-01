package impl

import (
	"grovehub/services/audit/internal/app/events/consumers/activity"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	activityrepo "grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/rejection"
)

type Consumer struct {
	*process.ProcessOperation
}

var _ activity.Consumer = (*Consumer)(nil)

func New(repository activityrepo.Repository, rejected rejection.Repository) activity.Consumer {
	return &Consumer{
		ProcessOperation: process.New(processimpl.New(repository, rejected)),
	}
}
