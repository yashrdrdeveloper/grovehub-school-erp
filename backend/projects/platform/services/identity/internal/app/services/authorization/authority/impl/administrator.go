package impl

import (
	"context"
	"strings"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/authorization/authority"
)

type AdministratorReader struct {
	counter accountrole.AdministratorCounter
}

var _ authority.AdministratorReader = (*AdministratorReader)(nil)

func NewAdministratorReader(counter accountrole.AdministratorCounter) authority.AdministratorReader {
	return &AdministratorReader{counter: counter}
}

func (reader *AdministratorReader) Count(ctx context.Context, tenantID string) (int64, error) {
	if utils.IsNull(ctx) || utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return 0, authority.ErrScopeRequired
	}
	if utils.IsNull(reader) || utils.IsNull(reader.counter) {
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
	count, err := reader.counter.CountAdministrators(ctx, tenantID, string(authconstants.RoleManagement), codes)
	if err != nil {
		return 0, err
	}
	return count, nil
}
