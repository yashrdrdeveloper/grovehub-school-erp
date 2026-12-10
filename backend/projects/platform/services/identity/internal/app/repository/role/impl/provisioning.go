package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
)

var _ role.ProvisioningRepository = (*Repository)(nil)

func (repository *Repository) CreateProvisioningRole(ctx context.Context, value entity.Role) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return coredatabase.ErrMissingDatabase
	}
	return coredatabase.TransactionDB(ctx, repository.db).Exec(queries.InsertProvisioningRole,
		value.RoleID, value.TenantID, value.Name, value.NormalizedName, value.Description, value.Status, value.SearchDetails, value.CreatedBy, value.UpdatedBy).Error
}
