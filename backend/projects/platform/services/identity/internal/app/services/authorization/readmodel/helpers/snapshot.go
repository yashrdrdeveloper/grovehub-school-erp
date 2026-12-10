package helpers

import (
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// Null columns represent missing joins; absence is never treated as active.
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

func HydrateSnapshot(rows []SnapshotRow) (authorizationrepo.Snapshot, error) {
	if utils.IsEmpty(rows) {
		return authorizationrepo.Snapshot{}, authorizationrepo.ErrNotFound
	}
	first := rows[0]
	snapshot := authorizationrepo.Snapshot{
		AccountID:   first.AccountID,
		TenantID:    first.TenantID,
		Status:      first.AccountStatus,
		Permissions: make(map[authconstants.PermissionCode]authorizationrepo.PermissionState),
		Features:    make(map[authconstants.FeatureCode]authorizationrepo.FeatureState),
	}
	roleIndexes := make(map[string]int)
	for _, row := range rows {
		if utils.IsNotEqual(row.AccountID, first.AccountID) || utils.IsNotEqual(row.TenantID, first.TenantID) || utils.IsNotEqual(row.AccountStatus, first.AccountStatus) {
			return authorizationrepo.Snapshot{}, authorizationrepo.ErrInvalidSnapshot
		}
		if err := appendGrant(&snapshot, roleIndexes, row); err != nil {
			return authorizationrepo.Snapshot{}, err
		}
	}
	return snapshot, nil
}

func appendGrant(snapshot *authorizationrepo.Snapshot, indexes map[string]int, row SnapshotRow) error {
	if utils.IsNull(row.RoleID) {
		return nil
	}
	if utils.IsNull(row.RoleTenantID) || utils.IsNotEqual(*row.RoleTenantID, snapshot.TenantID) || utils.IsEmpty(*row.RoleID) || utils.IsNull(row.RoleStatus) {
		return authorizationrepo.ErrInvalidSnapshot
	}
	index, exists := indexes[*row.RoleID]
	active := utils.IsEqual(*row.RoleStatus, string(domainconstants.RoleActive))
	if !exists {
		index = len(snapshot.Roles)
		indexes[*row.RoleID] = index
		snapshot.Roles = append(snapshot.Roles, authorizationrepo.RoleGrant{RoleID: *row.RoleID, TenantID: *row.RoleTenantID, Active: active})
	}
	if utils.IsNotEqual(snapshot.Roles[index].Active, active) {
		return authorizationrepo.ErrInvalidSnapshot
	}
	if utils.IsNull(row.PermissionCode) {
		return nil
	}
	state := authorizationrepo.PermissionState{Active: isTrue(row.PermissionActive)}
	if utils.IsNotNull(row.PermissionProjectID) {
		state.ProjectID = *row.PermissionProjectID
	}
	if utils.IsNotNull(row.FeatureCode) {
		state.Feature = *row.FeatureCode
		entitlement := authorizationrepo.FeatureState{Active: isTrue(row.FeatureActive), Enabled: isTrue(row.FeatureEnabled)}
		if previous, exists := snapshot.Features[state.Feature]; exists && utils.IsNotEqual(previous, entitlement) {
			return authorizationrepo.ErrInvalidSnapshot
		}
		snapshot.Features[state.Feature] = entitlement
	}
	if previous, exists := snapshot.Permissions[*row.PermissionCode]; exists && utils.IsNotEqual(previous, state) {
		return authorizationrepo.ErrInvalidSnapshot
	}
	snapshot.Permissions[*row.PermissionCode] = state
	snapshot.Roles[index].Permissions = append(snapshot.Roles[index].Permissions, *row.PermissionCode)
	return nil
}

func isTrue(value *bool) bool {
	return utils.IsNotNull(value) && *value
}
