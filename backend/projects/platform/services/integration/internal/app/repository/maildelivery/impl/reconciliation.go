package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	"github.com/google/uuid"
	"gorm.io/gorm"
	coredb "grovehub/libs/core/database"
	"grovehub/services/integration/internal/app/repository/maildelivery"
	constants "grovehub/services/integration/internal/app/repository/maildelivery/constants"
	queries "grovehub/services/integration/internal/app/repository/maildelivery/constants/query"
)

type receiptReader struct{ db *gorm.DB }

var _ maildelivery.ReceiptReader = (*receiptReader)(nil)

func NewReceiptReader(db *gorm.DB) maildelivery.ReceiptReader {
	return &receiptReader{db: db}
}

func (r *receiptReader) ListReceiptPage(ctx context.Context, tenantID, after string, limit int) ([]maildelivery.Receipt, error) {
	if err := authorizeReceiptRead(ctx, tenantID); err != nil {
		return nil, err
	}
	id, err := uuid.Parse(after)
	if r.db == nil || tenantID == "" || err != nil || id.String() != after || limit < 1 || limit > constants.MaxReceiptPageSize {
		return nil, errors.New(errorconstants.InvalidReceiptPageMessage)
	}
	rows := make([]maildelivery.Receipt, 0)
	err = coredb.TransactionDB(ctx, r.db).Raw(queries.ListReceipts, tenantID, after, limit).Scan(&rows).Error
	return rows, err
}
