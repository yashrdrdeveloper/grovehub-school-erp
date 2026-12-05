package helpers

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	"grovehub/services/identity/internal/app/repository/ownership"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/role/constants"
)

func NormalizePermissionUpdate(update role.DraftPermissionUpdate) (role.DraftPermissionUpdate, error) {
	if utils.IsEmpty(strings.TrimSpace(update.TenantID)) || utils.IsNotEqual(strings.TrimSpace(update.TenantID), update.TenantID) {
		return role.DraftPermissionUpdate{}, role.ErrScopeRequired
	}
	actorID, err := uuid.Parse(update.ActorID)
	if err != nil || utils.IsEqual(actorID, uuid.Nil) {
		return role.DraftPermissionUpdate{}, role.ErrInvalidPermissions
	}
	roleID, err := uuid.Parse(update.RoleID)
	if err != nil || utils.IsEqual(roleID, uuid.Nil) {
		return role.DraftPermissionUpdate{}, role.ErrNotFound
	}
	if update.Version < 1 {
		return role.DraftPermissionUpdate{}, role.ErrVersionConflict
	}
	if utils.IsNull(update.Codes) {
		return role.DraftPermissionUpdate{}, role.ErrInvalidPermissions
	}
	codes, valid := authhelpers.NormalizeDelegationSet(update.Codes)
	if !valid {
		return role.DraftPermissionUpdate{}, role.ErrInvalidPermissions
	}
	update.ActorID = actorID.String()
	update.RoleID = roleID.String()
	update.Codes = codes
	return update, nil
}

type registeredPermission struct {
	ProjectID   string
	ID          string
	Module      string
	FeatureCode string
}

// ResolvePermissionIDs is the offline platform-catalog resolver. Dynamic grants
// must instead use ResolveTenantPermissionIDs with live Registry ownership.
func ResolvePermissionIDs(db *gorm.DB, codes []authconstants.PermissionCode) ([]string, error) {
	return resolvePermissionIDs(db, "", "", codes)
}

func ResolveTenantPermissionIDs(ctx context.Context, db *gorm.DB, tenantID string, codes []authconstants.PermissionCode) ([]string, error) {
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return resolvePermissionIDs(db, tenantID, projectID, codes)
}

func resolvePermissionIDs(db *gorm.DB, tenantID, projectID string, codes []authconstants.PermissionCode) ([]string, error) {
	if utils.IsNull(db) {
		return nil, role.ErrInvalidPermissions
	}
	if _, valid := authhelpers.DelegationSet(codes); !valid {
		return nil, role.ErrInvalidPermissions
	}
	ids := make([]string, 0, len(codes))
	for _, code := range codes {
		definition, known := authhelpers.FindPermission(code)
		if !known && utils.IsEmpty(tenantID) {
			return nil, role.ErrInvalidPermissions
		}
		var stored registeredPermission
		result := db.Raw(constants.FindActivePermission, code, projectID, tenantID).Scan(&stored)
		if result.Error != nil {
			return nil, result.Error
		}
		if utils.IsNotEqual(result.RowsAffected, 1) || utils.IsEmpty(stored.ID) {
			return nil, role.ErrInvalidPermissions
		}
		if !authhelpers.MatchesTenantRegistration(code, authconstants.FeatureCode(stored.FeatureCode), stored.ProjectID, projectID) {
			return nil, role.ErrInvalidPermissions
		}
		if known && utils.IsNotEqual(stored.Module, definition.Module) {
			return nil, role.ErrInvalidPermissions
		}
		ids = append(ids, stored.ID)
	}
	return ids, nil
}
