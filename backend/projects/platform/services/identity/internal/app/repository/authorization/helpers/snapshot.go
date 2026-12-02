package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/feature"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/entity"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
)

// Null columns represent missing joins; absence is never treated as active.
type SnapshotRow struct {
	AccountID           string
	TenantID            string
	AccountStatus       entity.AccountStatus
	RoleID              *string
	RoleTenantID        *string
	RoleStatus          *string
	PermissionCode      *permission.Code
	PermissionActive    *bool
	PermissionProjectID *string
	FeatureCode         *feature.Code
	FeatureActive       *bool
	FeatureEnabled      *bool
}

func HydrateSnapshot(rows []SnapshotRow) (authorizationrepo.Snapshot, error) {
	if len(rows) == 0 {
		return authorizationrepo.Snapshot{}, authorizationrepo.ErrNotFound
	}
	first := rows[0]
	snapshot := authorizationrepo.Snapshot{
		AccountID:   first.AccountID,
		TenantID:    first.TenantID,
		Status:      first.AccountStatus,
		Permissions: make(map[permission.Code]authorizationrepo.PermissionState),
		Features:    make(map[feature.Code]authorizationrepo.FeatureState),
	}
	roleIndexes := make(map[string]int)
	for _, row := range rows {
		if utils.IsNotEqual(row.AccountID, first.AccountID) || utils.IsNotEqual(row.TenantID, first.TenantID) || row.AccountStatus != first.AccountStatus {
			return authorizationrepo.Snapshot{}, authorizationrepo.ErrInvalidSnapshot
		}
		if err := appendGrant(&snapshot, roleIndexes, row); err != nil {
			return authorizationrepo.Snapshot{}, err
		}
	}
	return snapshot, nil
}

func appendGrant(snapshot *authorizationrepo.Snapshot, indexes map[string]int, row SnapshotRow) error {
	if row.RoleID == nil {
		return nil
	}
	if row.RoleTenantID == nil || utils.IsNotEqual(*row.RoleTenantID, snapshot.TenantID) || utils.IsEmpty(*row.RoleID) || row.RoleStatus == nil {
		return authorizationrepo.ErrInvalidSnapshot
	}
	index, exists := indexes[*row.RoleID]
	active := utils.IsEqual(*row.RoleStatus, string(entity.RoleActive))
	if !exists {
		index = len(snapshot.Roles)
		indexes[*row.RoleID] = index
		snapshot.Roles = append(snapshot.Roles, authorizationrepo.RoleGrant{RoleID: *row.RoleID, TenantID: *row.RoleTenantID, Active: active})
	}
	if snapshot.Roles[index].Active != active {
		return authorizationrepo.ErrInvalidSnapshot
	}
	if row.PermissionCode == nil {
		return nil
	}
	state := authorizationrepo.PermissionState{Active: isTrue(row.PermissionActive)}
	if row.PermissionProjectID != nil {
		state.ProjectID = *row.PermissionProjectID
	}
	if row.FeatureCode != nil {
		state.Feature = *row.FeatureCode
		entitlement := authorizationrepo.FeatureState{Active: isTrue(row.FeatureActive), Enabled: isTrue(row.FeatureEnabled)}
		if previous, exists := snapshot.Features[state.Feature]; exists && previous != entitlement {
			return authorizationrepo.ErrInvalidSnapshot
		}
		snapshot.Features[state.Feature] = entitlement
	}
	if previous, exists := snapshot.Permissions[*row.PermissionCode]; exists && previous != state {
		return authorizationrepo.ErrInvalidSnapshot
	}
	snapshot.Permissions[*row.PermissionCode] = state
	snapshot.Roles[index].Permissions = append(snapshot.Roles[index].Permissions, *row.PermissionCode)
	return nil
}

func isTrue(value *bool) bool {
	return value != nil && *value
}
