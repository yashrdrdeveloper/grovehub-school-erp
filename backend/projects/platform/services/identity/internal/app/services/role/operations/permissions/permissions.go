package permissions

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/repository/role"
)

type Operation interface {
	Permissions(ctx context.Context, roleID string) (dto.PermissionSet, error)
	PreviewPermissions(ctx context.Context, roleID string, request dto.PreviewPermissions) (dto.PermissionPreview, error)
	ReplaceDraftPermissions(ctx context.Context, update role.DraftPermissionUpdate) (role.PermissionSet, error)
}
