package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	queries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
)

type Locker struct {
	db *gorm.DB
}

var _ authority.Locker = (*Locker)(nil)

func New(db *gorm.DB) authority.Locker {
	return &Locker{db: db}
}

func (locker *Locker) Run(ctx context.Context, tenantID string, operation func(context.Context) error) error {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) || utils.IsNull(ctx) || utils.IsNull(operation) {
		return authority.ErrScopeRequired
	}
	if utils.IsNull(locker) || utils.IsNull(locker.db) {
		return coredatabase.ErrMissingDatabase
	}
	return coredatabase.RunTransaction(ctx, locker.db, func(tx context.Context) error {
		if err := coredatabase.TransactionDB(tx, locker.db).Exec(queries.LockGlobalShared).Error; err != nil {
			return err
		}
		if err := coredatabase.TransactionDB(tx, locker.db).Exec(queries.LockTenant, tenantID).Error; err != nil {
			return err
		}
		return operation(tx)
	})
}
