package authorization

import (
	"context"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
)

// SnapshotRow is the persistence projection used to hydrate an authorization snapshot.
type SnapshotRow struct {
	AccountID           string
	TenantID            string
	AccountStatus       domainconstants.AccountStatus
	RoleID              *string
	RoleTenantID        *string
	RoleStatus          *string
	PermissionCode      *authconstants.PermissionCode
	PermissionActive    *bool
	PermissionProjectID *string
	FeatureCode         *authconstants.FeatureCode
	FeatureActive       *bool
	FeatureEnabled      *bool
}

// SnapshotReader loads persisted rows for one already scoped account.
type SnapshotReader interface {
	LoadSnapshotRows(ctx context.Context, projectID, tenantID, accountID string) ([]SnapshotRow, error)
}
