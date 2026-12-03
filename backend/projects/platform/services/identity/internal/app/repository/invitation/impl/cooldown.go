package impl

import (
	"context"
	"time"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/repository/invitation"
	queries "grovehub/services/identity/internal/app/repository/invitation/constants"
)

type CooldownReader struct {
	db *gorm.DB
}

var _ invitation.CooldownReader = (*CooldownReader)(nil)

func NewCooldownReader(db *gorm.DB) invitation.CooldownReader {
	return &CooldownReader{db: db}
}

func (reader *CooldownReader) RecentSetup(ctx context.Context, accountID string, since time.Time) (bool, error) {
	if reader.db == nil || !coredatabase.TransactionActive(ctx) {
		return false, coredatabase.ErrMissingDatabase
	}
	var row struct{ Recent bool }
	err := coredatabase.TransactionDB(ctx, reader.db).Raw(queries.RecentSetup, accountID, since).Scan(&row).Error
	return row.Recent, err
}
