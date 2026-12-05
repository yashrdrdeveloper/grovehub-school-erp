package helpers

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/role/constants"
)

func NormalizeTransition(request role.Transition) (role.Transition, error) {
	if strings.TrimSpace(request.TenantID) == "" || strings.TrimSpace(request.TenantID) != request.TenantID {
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
	if request.Status != entity.RoleActive && request.Status != entity.RoleInactive {
		return role.Transition{}, role.ErrInvalidTransition
	}
	request.ActorID = actor.String()
	request.RoleID = id.String()
	return request, nil
}

// CheckActivation supports the offline platform-catalog bootstrap only.
func CheckActivation(db *gorm.DB, detail role.Detail, codes []authconstants.PermissionCode) error {
	return checkActivation(db, detail, codes, func() error {
		_, err := ResolvePermissionIDs(db, codes)
		return err
	})
}

func CheckTenantActivation(ctx context.Context, db *gorm.DB, detail role.Detail, codes []authconstants.PermissionCode) error {
	return checkActivation(db, detail, codes, func() error {
		_, err := ResolveTenantPermissionIDs(ctx, db, detail.Role.TenantID, codes)
		return err
	})
}

func checkActivation(db *gorm.DB, detail role.Detail, codes []authconstants.PermissionCode, resolve func() error) error {
	if len(detail.Personas) == 0 || len(codes) == 0 {
		return role.ErrNotReady
	}
	for _, code := range detail.Personas {
		if !authhelpers.IsKnownPersona(code) {
			return role.ErrNotReady
		}
	}
	if err := resolve(); err != nil {
		return err
	}
	required := make(map[authconstants.FeatureCode]bool)
	for _, code := range codes {
		definition, known := authhelpers.FindPermission(code)
		// Dynamic feature activation and entitlement are checked atomically
		// by the scoped permission resolver.
		if known && definition.Feature != "" {
			required[definition.Feature] = true
		}
	}
	for code := range required {
		var count int64
		if err := db.Raw(constants.EnabledFeature, detail.Role.TenantID, code).Scan(&count).Error; err != nil {
			return err
		}
		if count != 1 {
			return role.ErrNotReady
		}
	}
	return nil
}
