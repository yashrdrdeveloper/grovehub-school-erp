package helpers

import (
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
	activityrepo "grovehub/services/audit/internal/app/repository/activity/impl"
	eventreceiptrepo "grovehub/services/audit/internal/app/repository/eventreceipt/impl"
	replayrepo "grovehub/services/audit/internal/app/repository/replayrun/impl"
	"grovehub/services/audit/internal/app/services/replay"
	replayimpl "grovehub/services/audit/internal/app/services/replay/impl"
	eventvalidatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
	validatorimpl "grovehub/services/audit/internal/app/validators/replay/impl"
)

// NewReplayService composes the operator's Audit-local repositories and validator.
func NewReplayService(db *gorm.DB, source messaging.ReplaySource) replay.Service {
	var unit coredatabase.UnitOfWork
	if utils.IsNotNull(db) {
		unit = coredatabase.NewUnitOfWork(db)
	}

	return replayimpl.New(
		unit,
		source,
		activityrepo.New(db),
		eventreceiptrepo.New(db),
		replayrepo.New(db),
		validatorimpl.New(),
		eventvalidatorimpl.New(),
		activitymapper.NewActivityMapper(),
	)
}
