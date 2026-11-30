package helpers

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/ownership"
	"grovehub/services/identity/internal/app/repository/role/constants"
)

func NormalizePermissionUpdate(update role.DraftPermissionUpdate) (role.DraftPermissionUpdate, error) {
	if strings.TrimSpace(update.TenantID) == "" || strings.TrimSpace(update.TenantID) != update.TenantID {
		return role.DraftPermissionUpdate{}, role.ErrScopeRequired
	}
	actorID, err := uuid.Parse(update.ActorID)
	if err != nil || actorID == uuid.Nil {
		return role.DraftPermissionUpdate{}, role.ErrInvalidPermissions
	}
	roleID, err := uuid.Parse(update.RoleID)
	if err != nil || roleID == uuid.Nil {
		return role.DraftPermissionUpdate{}, role.ErrNotFound
	}
	if update.Version < 1 {
		return role.DraftPermissionUpdate{}, role.ErrVersionConflict
	}
	if update.Codes == nil || len(update.Codes) > permission.MaxRolePermissions {
		return role.DraftPermissionUpdate{}, role.ErrInvalidPermissions
	}
	seen := make(map[permission.Code]bool, len(update.Codes))
	for _, code := range update.Codes {
		if !permission.IsDelegationCandidate(code) || seen[code] {
			return role.DraftPermissionUpdate{}, role.ErrInvalidPermissions
		}
		seen[code] = true
	}
	update.ActorID = actorID.String()
	update.RoleID = roleID.String()
	update.Codes = slices.Clone(update.Codes)
	slices.Sort(update.Codes)
	return update, nil
}

type registeredPermission struct {
	ProjectID string
	ID          string
	Module      string
	FeatureCode string
}

// ResolvePermissionIDs is the offline platform-catalog resolver. Dynamic grants
// must instead use ResolveTenantPermissionIDs with live Registry ownership.
func ResolvePermissionIDs(db *gorm.DB, codes []permission.Code) ([]string, error) {
	return resolvePermissionIDs(db, "", "", codes)
}

func ResolveTenantPermissionIDs(ctx context.Context, db *gorm.DB, tenantID string, codes []permission.Code) ([]string, error) {
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return resolvePermissionIDs(db, tenantID, projectID, codes)
}

func resolvePermissionIDs(db *gorm.DB, tenantID, projectID string, codes []permission.Code) ([]string, error) {
	if db == nil || len(codes) > permission.MaxRolePermissions {
		return nil, role.ErrInvalidPermissions
	}
	ids := make([]string, 0, len(codes))
	for _, code := range codes {
		definition, known := permission.Find(code)
		if known && !permission.CanDelegateToTenant(code) {
			return nil, role.ErrInvalidPermissions
		}
		if !known && (projectID == "" || permission.ProjectCodeOwner(string(code)) != projectID || tenantID == "") {
			return nil, role.ErrInvalidPermissions
		}
		var stored registeredPermission
		result := db.Raw(constants.FindActivePermission, code, projectID, tenantID).Scan(&stored)
		if result.Error != nil {
			return nil, result.Error
		}
		if result.RowsAffected != 1 || stored.ID == "" {
			return nil, role.ErrInvalidPermissions
		}
		if known {
			if stored.ProjectID != "" || stored.Module != definition.Module || stored.FeatureCode != string(definition.Feature) {
				return nil, role.ErrInvalidPermissions
			}
		} else if stored.ProjectID != projectID || permission.ProjectCodeOwner(stored.FeatureCode) != projectID {
			return nil, role.ErrInvalidPermissions
		}
		ids = append(ids, stored.ID)
	}
	return ids, nil
}
