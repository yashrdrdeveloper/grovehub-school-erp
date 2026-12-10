package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
)

type CatalogReader struct {
	db *gorm.DB
}

var _ role.CatalogReader = (*CatalogReader)(nil)

func NewCatalogReader(db *gorm.DB) role.CatalogReader {
	return &CatalogReader{db: db}
}

func (reader *CatalogReader) ListActive(ctx context.Context, tenantID string) ([]dto.Role, error) {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return nil, role.ErrScopeRequired
	}
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.db) {
		return nil, coredatabase.ErrMissingDatabase
	}
	result := make([]dto.Role, 0)
	err := coredatabase.TransactionDB(ctx, reader.db).Raw(queries.ListActive, tenantID).Scan(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}
