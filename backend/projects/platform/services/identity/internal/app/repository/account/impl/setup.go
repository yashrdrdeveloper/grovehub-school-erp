package impl

import (
	"context"
	"time"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/account/constants"
)

type SetupWriter struct {
	db *gorm.DB
}

var _ account.SetupWriter = (*SetupWriter)(nil)

func NewSetupWriter(db *gorm.DB) account.SetupWriter {
	return &SetupWriter{db: db}
}

func (writer *SetupWriter) ActivateSetup(ctx context.Context, tenantID string, accountID string, version int64, at time.Time) error {
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) || !coredatabase.TransactionActive(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(accountID) || version < 1 || at.IsZero() {
		return account.ErrConflict
	}
	result := coredatabase.TransactionDB(ctx, writer.db).Exec(constants.ChangeStatus, entity.Active, at, tenantID, accountID, version, entity.PendingSetup)
	if result.Error != nil {
		return result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) {
		return account.ErrVersionConflict
	}
	return nil
}
