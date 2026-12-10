package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/authorization/helpers"
	"grovehub/services/identity/internal/app/services/capability/readmodel"
	queries "grovehub/services/identity/internal/app/services/capability/readmodel/constants/query"
)

type Reader struct {
	db *gorm.DB
}

var _ capability.Reader = (*Reader)(nil)

func New(db *gorm.DB) capability.Reader {
	return &Reader{db: db}
}

func (reader *Reader) Available(ctx context.Context, tenantID string) ([]capability.Entry, error) {
	if utils.IsNull(ctx) || utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return nil, authority.ErrScopeRequired
	}
	if utils.IsNull(reader) || utils.IsNull(reader.db) {
		return nil, coredatabase.ErrMissingDatabase
	}
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows := make([]capability.Entry, 0)
	err = coredatabase.TransactionDB(ctx, reader.db).Raw(queries.Available, tenantID, projectID).Scan(&rows).Error
	return rows, err
}
