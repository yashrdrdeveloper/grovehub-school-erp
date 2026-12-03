package impl

import (
	"context"
	"encoding/json"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
)

type Reader struct {
	db *gorm.DB
}

var _ approval.Reader = (*Reader)(nil)

func NewReader(db *gorm.DB) approval.Reader {
	return &Reader{db: db}
}

func (reader *Reader) scoped(ctx context.Context, visibility approval.Visibility) (*gorm.DB, error) {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.db) || utils.IsEmpty(visibility.TenantID) || utils.IsEmpty(visibility.AccountID) || visibility.Now.IsZero() {
		return nil, approval.ErrInvalid
	}
	db := coredatabase.TransactionDB(ctx, reader.db).Table(constants.RequestTable).Where(constants.TenantPredicate, visibility.TenantID)
	if !visibility.Inbox {
		return db.Where(constants.RequesterPredicate, visibility.AccountID), nil
	}
	grants, err := json.Marshal(append([]approval.EligibleGrant{}, visibility.Grants...))
	if err != nil {
		return nil, err
	}
	return db.Where(constants.Inbox, visibility.Now, visibility.AccountID, visibility.AccountID, string(grants)), nil
}
