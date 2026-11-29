package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/integration/internal/app/entity"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/repository/connection/constants"
)

func (r *ConnectionRepository) Get(ctx context.Context, tenantID, id string) (entity.Connection, error) {
	var c entity.Connection
	err := coredatabase.TransactionDB(ctx, r.db).Where(constants.TenantConnection, tenantID, id).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, integrationrepository.ErrConnectionNotFound
	}
	return c, err
}

func (r *ConnectionRepository) GetByID(ctx context.Context, id string) (entity.Connection, error) {
	var c entity.Connection
	err := coredatabase.TransactionDB(ctx, r.db).Where(constants.ConnectionID, id).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, integrationrepository.ErrConnectionNotFound
	}
	return c, err
}

func (r *ConnectionRepository) List(ctx context.Context, tenantID, ownerGID string) ([]entity.Connection, error) {
	rows := make([]entity.Connection, 0)
	err := coredatabase.TransactionDB(ctx, r.db).Where(constants.TenantOwner, tenantID, ownerGID).Order(constants.ConnectionOrder).Limit(constants.ConnectionListLimit).Find(&rows).Error
	return rows, err
}
