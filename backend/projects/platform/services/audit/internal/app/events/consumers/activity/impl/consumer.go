package impl

import (
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/audit/internal/app/events/consumers/activity"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	activityrepo "grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/eventreceipt"
	"grovehub/services/audit/internal/app/repository/rejectedevent"
)

type Consumer struct {
	*process.ProcessOperation
}

var _ activity.Consumer = (*Consumer)(nil)

func New(unit coredatabase.UnitOfWork, repository activityrepo.Repository, receipts eventreceipt.Repository, rejected rejection.Repository) activity.Consumer {
	return &Consumer{
		ProcessOperation: process.New(processimpl.New(unit, repository, receipts, rejected)),
	}
}
