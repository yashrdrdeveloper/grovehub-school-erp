package impl

import (
	"gorm.io/gorm"

	"grovehub/services/integration/internal/app/repository/webhooksubscription"
)

type WatchRepository struct {
	db *gorm.DB
}

var _ watch.WatchRepository = (*WatchRepository)(nil)
var _ watch.PagedRepository = (*WatchRepository)(nil)

func NewWatchRepository(db *gorm.DB) *WatchRepository {
	return &WatchRepository{db: db}
}
