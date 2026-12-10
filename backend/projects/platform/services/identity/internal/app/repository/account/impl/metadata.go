package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"math"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/account"
	queries "grovehub/services/identity/internal/app/repository/account/constants/query"
)

type MetadataWriter struct {
	db *gorm.DB
}

var _ account.MetadataWriter = (*MetadataWriter)(nil)

func NewMetadataWriter(db *gorm.DB) account.MetadataWriter {
	return &MetadataWriter{db: db}
}

func (writer *MetadataWriter) UpdateMetadata(ctx context.Context, request account.MetadataUpdate) error {
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) || !coredatabase.TransactionActive(ctx) || utils.IsEmpty(request.TenantID) || utils.IsEmpty(request.AccountID) || request.Version < 1 || request.Version == math.MaxInt64 || utils.IsEmpty(request.Username) || request.UpdatedAt.IsZero() || (utils.IsNotEqual(request.Status, domainconstants.Active) && utils.IsNotEqual(request.Status, domainconstants.PendingSetup)) {
		return account.ErrConflict
	}
	result := coredatabase.TransactionDB(ctx, writer.db).Exec(queries.UpdateMetadata, request.Username, request.SearchDetails, request.UpdatedAt, request.TenantID, request.AccountID, request.Version, request.Status)
	if result.Error != nil {
		return mapWriteError(result.Error)
	}
	if result.RowsAffected != 1 {
		return account.ErrVersionConflict
	}
	return nil
}
