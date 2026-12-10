package impl

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/constants"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	queries "grovehub/services/identity/internal/app/repository/registrationreceipt/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ registrationreceipt.Repository = (*Repository)(nil)

func New(db *gorm.DB) registrationreceipt.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Find(ctx context.Context, tenantID string, actorID string, key string) (registrationreceipt.Lookup, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) || !coredatabase.TransactionActive(ctx) ||
		utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) ||
		utils.IsEmpty(actorID) || utils.IsEmpty(key) {
		return registrationreceipt.Lookup{}, registrationreceipt.ErrTransactionRequired
	}
	var receipt registrationreceipt.Lookup
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.Find, tenantID, actorID, key).Scan(&receipt)
	if result.Error != nil {
		return registrationreceipt.Lookup{}, result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) {
		return registrationreceipt.Lookup{}, registrationreceipt.ErrNotFound
	}
	return receipt, nil
}

func (repository *Repository) Create(ctx context.Context, receipt entity.RegistrationReceipt) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) || !coredatabase.TransactionActive(ctx) ||
		utils.IsEmpty(receipt.TenantID) || utils.IsEmpty(receipt.ActorID) || utils.IsEmpty(receipt.IdempotencyKey) {
		return registrationreceipt.ErrTransactionRequired
	}
	err := coredatabase.TransactionDB(ctx, repository.db).Exec(queries.Insert,
		receipt.TenantID, receipt.ActorID, receipt.IdempotencyKey, receipt.RequestSHA256,
		receipt.AccountID, receipt.EventID, receipt.CreatedAt).Error
	if err == nil {
		return nil
	}
	var postgres *pgconn.PgError
	if errors.As(err, &postgres) && postgres.Code == constants.UniqueViolationSQLState {
		return registrationreceipt.ErrConflict
	}
	return err
}
