package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/invitation"
	queries "grovehub/services/identity/internal/app/repository/invitation/constants/query"
)

type deliveryReader struct{ db *gorm.DB }

func NewDeliveryReader(db *gorm.DB) invitation.DeliveryReader {
	return &deliveryReader{db: db}
}

func (r *deliveryReader) ListDeliveryPage(ctx context.Context, tenantID, after string, limit int) ([]invitation.Delivery, error) {
	id, err := uuid.Parse(after)
	if utils.IsNull(ctx) || utils.IsNull(r) || utils.IsNull(r.db) || utils.IsEmpty(tenantID) || err != nil || utils.IsNotEqual(id.String(), after) || limit < 1 || limit > 500 {
		return nil, errors.New(errorconstants.InvalidInvitationDeliveryPageMessage)
	}
	rows := make([]invitation.Delivery, 0)
	err = coredb.TransactionDB(ctx, r.db).Raw(queries.ListDeliveryPage, tenantID, after, limit).Scan(&rows).Error
	return rows, err
}
