package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role"
	"grovehub/services/identity/internal/app/services/role/operations/metadata"
	"grovehub/services/identity/internal/app/services/role/operations/permissions"
	"grovehub/services/identity/internal/app/services/role/operations/read"
)

// @Service
type Service struct {
	metadata    metadata.Operation
	read        read.Operation
	permissions permissions.Operation
}

var _ role.Service = (*Service)(nil)

func New(metadataOperation metadata.Operation, readOperation read.Operation, permissionOperation permissions.Operation) role.Service {
	return &Service{
		metadata:    metadataOperation,
		read:        readOperation,
		permissions: permissionOperation,
	}
}

func (service *Service) CreateDraft(ctx context.Context, request dto.CreateDraft) (dto.Detail, error) {
	if utils.IsNull(service) || utils.IsNull(service.metadata) {
		return dto.Detail{}, authorization.ErrUnavailable
	}
	return service.metadata.CreateDraft(ctx, request)
}

func (service *Service) UpdateMetadata(ctx context.Context, roleID string, request dto.UpdateMetadata) (dto.Detail, error) {
	if utils.IsNull(service) || utils.IsNull(service.metadata) {
		return dto.Detail{}, authorization.ErrUnavailable
	}
	return service.metadata.UpdateMetadata(ctx, roleID, request)
}

func (service *Service) Get(ctx context.Context, roleID string) (dto.Detail, error) {
	if utils.IsNull(service) || utils.IsNull(service.read) {
		return dto.Detail{}, authorization.ErrUnavailable
	}
	return service.read.Get(ctx, roleID)
}

func (service *Service) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Detail], error) {
	if utils.IsNull(service) || utils.IsNull(service.read) {
		return coresearch.Result[dto.Detail]{}, authorization.ErrUnavailable
	}
	return service.read.Search(ctx, request)
}

func (service *Service) Permissions(ctx context.Context, roleID string) (dto.PermissionSet, error) {
	if utils.IsNull(service) || utils.IsNull(service.permissions) {
		return dto.PermissionSet{}, authorization.ErrUnavailable
	}
	return service.permissions.Permissions(ctx, roleID)
}

func (service *Service) PreviewPermissions(ctx context.Context, roleID string, request dto.PreviewPermissions) (dto.PermissionPreview, error) {
	if utils.IsNull(service) || utils.IsNull(service.permissions) {
		return dto.PermissionPreview{}, authorization.ErrUnavailable
	}
	return service.permissions.PreviewPermissions(ctx, roleID, request)
}
