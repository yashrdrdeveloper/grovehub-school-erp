package helpers

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/repository/role"
	tenantfeaturerepo "grovehub/services/identity/internal/app/repository/tenantfeature"
	ownership "grovehub/services/identity/internal/app/services/authorization/helpers"
)

// NormalizePermissionUpdate validates and canonicalizes a requested draft grant set.
func NormalizePermissionUpdate(update role.DraftPermissionUpdate) (role.DraftPermissionUpdate, error) {
	if utils.IsEmpty(update.TenantID) || utils.IsNotEqual(update.TenantID, stringTrimSpace(update.TenantID)) {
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
	update.ActorID, update.RoleID, update.Codes = actorID.String(), roleID.String(), codes
	return update, nil
}

// NormalizeTransition validates identifiers and a requested lifecycle state.
func NormalizeTransition(request role.Transition) (role.Transition, error) {
	if utils.IsEmpty(request.TenantID) || utils.IsNotEqual(request.TenantID, stringTrimSpace(request.TenantID)) {
		return role.Transition{}, role.ErrScopeRequired
	}
	actor, err := uuid.Parse(request.ActorID)
	if err != nil || actor == uuid.Nil {
		return role.Transition{}, role.ErrInvalidTransition
	}
	id, err := uuid.Parse(request.RoleID)
	if err != nil || id == uuid.Nil {
		return role.Transition{}, role.ErrNotFound
	}
	if request.Version < 1 {
		return role.Transition{}, role.ErrVersionConflict
	}
	if request.Status != domainconstants.RoleActive && request.Status != domainconstants.RoleInactive {
		return role.Transition{}, role.ErrInvalidTransition
	}
	request.ActorID, request.RoleID = actor.String(), id.String()
	return request, nil
}

// ResolveTenantPermissionIDs validates permission ownership and returns the
// persisted IDs through the Permission entity repository.
func ResolveTenantPermissionIDs(ctx context.Context, tenantID string, codes []authconstants.PermissionCode, reader permissionrepo.TenantCatalogReader) ([]string, error) {
	if utils.IsNull(reader) {
		return nil, role.ErrInvalidPermissions
	}
	if _, valid := authhelpers.DelegationSet(codes); !valid {
		return nil, role.ErrInvalidPermissions
	}
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(codes))
	for _, code := range codes {
		definition, known := authhelpers.FindPermission(code)
		if !known && utils.IsEmpty(tenantID) {
			return nil, role.ErrInvalidPermissions
		}
		stored, err := reader.FindActiveForTenant(ctx, string(code), tenantID, projectID)
		if err != nil {
			if errors.Is(err, permissionrepo.ErrNotFound) {
				return nil, role.ErrInvalidPermissions
			}
			return nil, err
		}
		if utils.IsEmpty(stored.ID) || !authhelpers.MatchesTenantRegistration(code, authconstants.FeatureCode(stored.FeatureCode), stored.ProjectID, projectID) || (known && utils.IsNotEqual(stored.Module, definition.Module)) {
			return nil, role.ErrInvalidPermissions
		}
		ids = append(ids, stored.ID)
	}
	return ids, nil
}

// ResolvePermissionIDs resolves only the built-in platform catalog for offline provisioning.
func ResolvePermissionIDs(ctx context.Context, codes []authconstants.PermissionCode, reader permissionrepo.TenantCatalogReader) ([]string, error) {
	if utils.IsNull(reader) {
		return nil, role.ErrInvalidPermissions
	}
	if _, valid := authhelpers.DelegationSet(codes); !valid {
		return nil, role.ErrInvalidPermissions
	}
	ids := make([]string, 0, len(codes))
	for _, code := range codes {
		definition, known := authhelpers.FindPermission(code)
		if !known {
			return nil, role.ErrInvalidPermissions
		}
		stored, err := reader.FindActiveForTenant(ctx, string(code), "", "")
		if err != nil {
			if errors.Is(err, permissionrepo.ErrNotFound) {
				return nil, role.ErrInvalidPermissions
			}
			return nil, err
		}
		if utils.IsEmpty(stored.ID) || !authhelpers.MatchesTenantRegistration(code, authconstants.FeatureCode(stored.FeatureCode), stored.ProjectID, "") || utils.IsNotEqual(stored.Module, definition.Module) {
			return nil, role.ErrInvalidPermissions
		}
		ids = append(ids, stored.ID)
	}
	return ids, nil
}

func CheckTenantActivation(ctx context.Context, detail role.Detail, codes []authconstants.PermissionCode, permissions permissionrepo.TenantCatalogReader, features tenantfeaturerepo.Reader) error {
	if len(detail.Personas) == 0 || len(codes) == 0 {
		return role.ErrNotReady
	}
	for _, persona := range detail.Personas {
		if !authhelpers.IsKnownPersona(persona) {
			return role.ErrNotReady
		}
	}
	if _, err := ResolveTenantPermissionIDs(ctx, detail.Role.TenantID, codes, permissions); err != nil {
		return err
	}
	required := make(map[authconstants.FeatureCode]bool)
	for _, code := range codes {
		definition, known := authhelpers.FindPermission(code)
		if known && definition.Feature != "" {
			required[definition.Feature] = true
		}
	}
	for feature := range required {
		enabled, err := features.IsEnabled(ctx, detail.Role.TenantID, string(feature))
		if err != nil {
			return err
		}
		if !enabled {
			return role.ErrNotReady
		}
	}
	return nil
}

func stringTrimSpace(value string) string { return strings.TrimSpace(value) }
