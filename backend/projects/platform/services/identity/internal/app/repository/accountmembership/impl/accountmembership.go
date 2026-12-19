package impl

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/accountmembership"
)

type Repository struct{ db *gorm.DB }

var _ accountmembership.Repository = (*Repository)(nil)

func New(db *gorm.DB) accountmembership.Repository { return &Repository{db: db} }

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}

func (repository *Repository) Create(ctx context.Context, membership entity.AccountMembership) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	if !validTenant(membership.TenantID) || !validID(membership.AccountID) || membership.Version < 1 || strings.TrimSpace(membership.Status) == "" {
		return accountmembership.ErrNotFound
	}
	return coredatabase.TransactionDB(ctx, repository.db).Create(&membership).Error
}

func (repository *Repository) Find(ctx context.Context, tenantID, accountID string) (entity.AccountMembership, error) {
	if !repository.available(ctx) {
		return entity.AccountMembership{}, coredatabase.ErrMissingDatabase
	}
	if !validTenant(tenantID) || !validID(accountID) {
		return entity.AccountMembership{}, accountmembership.ErrNotFound
	}
	var membership entity.AccountMembership
	result := coredatabase.TransactionDB(ctx, repository.db).
		Where("tenant_id = ? AND account_id = ?", tenantID, accountID).Find(&membership)
	if result.Error != nil {
		return entity.AccountMembership{}, result.Error
	}
	if result.RowsAffected == 0 {
		return entity.AccountMembership{}, accountmembership.ErrNotFound
	}
	return membership, nil
}

func (repository *Repository) ListByAccountID(ctx context.Context, accountID string) ([]entity.AccountMembership, error) {
	if !repository.available(ctx) {
		return nil, coredatabase.ErrMissingDatabase
	}
	if !validID(accountID) {
		return nil, accountmembership.ErrNotFound
	}
	var memberships []entity.AccountMembership
	err := coredatabase.TransactionDB(ctx, repository.db).
		Where("account_id = ?", accountID).Order("tenant_id").Find(&memberships).Error
	return memberships, err
}

func validID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil
}

func validTenant(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}
