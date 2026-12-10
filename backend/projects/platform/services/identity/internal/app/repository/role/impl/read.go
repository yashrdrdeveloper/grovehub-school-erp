package impl

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
)

func (repository *Repository) FindByID(ctx context.Context, tenantID string, roleID string) (role.Detail, error) {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return role.Detail{}, role.ErrScopeRequired
	}
	identifier, err := uuid.Parse(roleID)
	if err != nil || identifier == uuid.Nil {
		return role.Detail{}, role.ErrNotFound
	}
	if !repository.available(ctx) {
		return role.Detail{}, coredatabase.ErrMissingDatabase
	}
	var row detailRow
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.FindDetail, tenantID, identifier.String()).Scan(&row)
	if result.Error != nil {
		return role.Detail{}, result.Error
	}
	if result.RowsAffected != 1 || utils.IsNotEqual(row.RoleID, identifier.String()) || utils.IsNotEqual(row.TenantID, tenantID) {
		return role.Detail{}, role.ErrNotFound
	}
	detail := role.Detail{Role: row.Role}
	if err := json.Unmarshal([]byte(row.PersonaJSON), &detail.Personas); err != nil {
		return role.Detail{}, err
	}
	return detail, nil
}
