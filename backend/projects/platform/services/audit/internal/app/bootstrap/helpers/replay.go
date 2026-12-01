package helpers

import (
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	activityrepo "grovehub/services/audit/internal/app/repository/activity/impl"
	replayrepo "grovehub/services/audit/internal/app/repository/replay/impl"
	"grovehub/services/audit/internal/app/services/replay"
	replayimpl "grovehub/services/audit/internal/app/services/replay/impl"
	validatorimpl "grovehub/services/audit/internal/app/validators/replay/impl"
	"grovehub/services/infrastructure/client/messaging"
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
		replayrepo.New(db),
		validatorimpl.New(),
	)
}
