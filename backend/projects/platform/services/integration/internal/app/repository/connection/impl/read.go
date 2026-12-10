package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/integration/internal/app/entity"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	constants "grovehub/services/integration/internal/app/repository/connection/constants"
	queries "grovehub/services/integration/internal/app/repository/connection/constants/query"
)

func (r *ConnectionRepository) Get(ctx context.Context, tenantID, id string) (entity.Connection, error) {
	var c entity.Connection
	err := coredatabase.TransactionDB(ctx, r.db).Where(queries.TenantConnection, tenantID, id).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, integrationrepository.ErrConnectionNotFound
	}
	return c, err
}

func (r *ConnectionRepository) GetByID(ctx context.Context, id string) (entity.Connection, error) {
	var c entity.Connection
	err := coredatabase.TransactionDB(ctx, r.db).Where(queries.ConnectionID, id).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, integrationrepository.ErrConnectionNotFound
	}
	if err != nil {
		return entity.Connection{}, err
	}
	return c, nil
}

func (r *ConnectionRepository) List(ctx context.Context, tenantID, ownerGID string) ([]entity.Connection, error) {
	rows := make([]entity.Connection, 0)
	err := coredatabase.TransactionDB(ctx, r.db).Where(queries.TenantOwner, tenantID, ownerGID).Order(queries.ConnectionOrder).Limit(constants.ConnectionListLimit).Find(&rows).Error
	return rows, err
}
