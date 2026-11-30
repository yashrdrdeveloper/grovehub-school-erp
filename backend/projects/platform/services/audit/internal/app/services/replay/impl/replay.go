package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/repository/activity"
	replayrepoimpl "grovehub/services/audit/internal/app/repository/replay/impl"
	"grovehub/services/audit/internal/app/services/replay"
	operation "grovehub/services/audit/internal/app/services/replay/operations/replay"
	strategy "grovehub/services/audit/internal/app/services/replay/operations/replay/strategies/impl"
	validatorimpl "grovehub/services/audit/internal/app/validators/replay/impl"
	"grovehub/services/infrastructure/client/messaging"
)

// @Service
type Service struct {
	*operation.ReplayOperation
}

var _ replay.Service = (*Service)(nil)

func New(db *gorm.DB, source messaging.ReplaySource, repository activity.Repository) replay.Service {
	return &Service{ReplayOperation: operation.New(strategy.New(
		db, source, repository, replayrepoimpl.New(db), validatorimpl.New(),
	))}
}
