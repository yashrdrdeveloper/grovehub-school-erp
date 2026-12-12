package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
	queries "grovehub/services/identity/internal/app/transactions/advisorylock/constants/query"
)

type locker struct{ db *gorm.DB }

var _ advisorylock.Locker = (*locker)(nil)

func New(db *gorm.DB) advisorylock.Locker { return &locker{db: db} }

func (l *locker) GlobalShared(ctx context.Context) error {
	return database.TransactionDB(ctx, l.db).Exec(queries.GlobalShared).Error
}

func (l *locker) GlobalExclusive(ctx context.Context) error {
	return database.TransactionDB(ctx, l.db).Exec(queries.GlobalExclusive).Error
}

func (l *locker) Tenant(ctx context.Context, tenantID string) error {
	return database.TransactionDB(ctx, l.db).Exec(queries.Tenant, tenantID).Error
}

func (l *locker) RBACProvision(ctx context.Context) error {
	return database.TransactionDB(ctx, l.db).Exec(queries.RBACProvision).Error
}

func (l *locker) ApprovalPolicyProvisioning(ctx context.Context) error {
	return database.TransactionDB(ctx, l.db).Exec(queries.ApprovalPolicyProvisioning).Error
}

func (l *locker) BootstrapAdministrator(ctx context.Context) error {
	return database.TransactionDB(ctx, l.db).Exec(queries.BootstrapAdministrator).Error
}
