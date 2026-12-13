package impl

import (
	coredatabase "grovehub/libs/core/database"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/eventreceipt"
	replayrepo "grovehub/services/audit/internal/app/repository/replayrun"
	"grovehub/services/audit/internal/app/services/replay"
	operation "grovehub/services/audit/internal/app/services/replay/operations/replay"
	operationimpl "grovehub/services/audit/internal/app/services/replay/operations/replay/impl"
	strategy "grovehub/services/audit/internal/app/services/replay/operations/replay/strategies/impl"
	eventvalidator "grovehub/services/audit/internal/app/validators/events"
	validator "grovehub/services/audit/internal/app/validators/replay"
)

// @Service
type Service struct {
	operation.ReplayOperation
}

var _ replay.Service = (*Service)(nil)

func New(unit coredatabase.UnitOfWork, source messaging.ReplaySource, repository activity.Repository, receipts eventreceipt.Repository, runs replayrepo.Repository, rules validator.ReplayValidator, events eventvalidator.EventValidator, mapper activitymapper.ActivityMapper) replay.Service {
	return &Service{ReplayOperation: operationimpl.New(strategy.New(
		unit, source, repository, receipts, runs, rules, events, mapper,
	))}
}
