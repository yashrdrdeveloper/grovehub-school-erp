package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	"grovehub/services/identity/internal/app/services/authorization/authority"
	queries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
)

type AdministratorReader struct {
	db *gorm.DB
}

var _ authority.AdministratorReader = (*AdministratorReader)(nil)

func NewAdministratorReader(db *gorm.DB) authority.AdministratorReader {
	return &AdministratorReader{db: db}
}

func (reader *AdministratorReader) Count(ctx context.Context, tenantID string) (int64, error) {
	if utils.IsNull(ctx) || utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return 0, authority.ErrScopeRequired
	}
	if utils.IsNull(reader) || utils.IsNull(reader.db) {
		return 0, coredatabase.ErrMissingDatabase
	}
	required := authhelpers.AdministratorRecoveryCapabilities()
	codes := make([]string, 0, len(required))
	for _, code := range required {
		definition, known := authhelpers.FindPermission(code)
		if !known || utils.IsNotEqual(definition.Feature, authconstants.RoleManagement) {
			return 0, authority.ErrBootstrapRequired
		}
		codes = append(codes, string(code))
	}
	var count int64
	err := coredatabase.TransactionDB(ctx, reader.db).Raw(queries.CountAdministrators, tenantID, authconstants.RoleManagement, codes, len(codes)).Scan(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}
