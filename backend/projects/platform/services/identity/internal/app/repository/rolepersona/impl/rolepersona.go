package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/rolepersona"
	queries "grovehub/services/identity/internal/app/repository/rolepersona/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ rolepersona.Repository = (*Repository)(nil)

func New(db *gorm.DB) rolepersona.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Create(ctx context.Context, persona entity.RolePersona) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	if !coredatabase.TransactionActive(ctx) {
		return rolepersona.ErrTransactionRequired
	}
	if utils.IsEmpty(persona.TenantID) || utils.IsEmpty(persona.RoleID) || utils.IsEmpty(persona.PersonaCode) {
		return rolepersona.ErrInvalid
	}
	return coredatabase.TransactionDB(ctx, repository.db).Exec(queries.Insert, persona.TenantID, persona.RoleID, persona.PersonaCode).Error
}

func (repository *Repository) DeleteForRole(ctx context.Context, tenantID string, roleID string) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	if !coredatabase.TransactionActive(ctx) {
		return rolepersona.ErrTransactionRequired
	}
	if utils.IsEmpty(tenantID) || utils.IsEmpty(roleID) {
		return rolepersona.ErrInvalid
	}
	return coredatabase.TransactionDB(ctx, repository.db).Exec(queries.DeleteForRole, tenantID, roleID).Error
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
