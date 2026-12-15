package connection

import (
	"context"

	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDB(databaseURL string) (*gorm.DB, error) {
	return gorm.Open(gormpostgres.Open(databaseURL), &gorm.Config{})
}

// NewDBContext verifies the connection with the caller's deadline.
func NewDBContext(ctx context.Context, dsn string) (*gorm.DB, error) {
	if ctx == nil {
		return nil, context.Canceled
	}
	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		return nil, err
	}
	raw, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err = raw.PingContext(ctx); err != nil {
		_ = raw.Close()
		return nil, err
	}
	return db, nil
}
