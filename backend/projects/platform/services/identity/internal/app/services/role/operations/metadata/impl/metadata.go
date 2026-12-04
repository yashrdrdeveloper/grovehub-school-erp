package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/constants/persona"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	"grovehub/services/identity/internal/app/repository/authority"
	repo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role/operations/metadata"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/role"
)

// Operation owns audited draft metadata mutations.
type Operation struct {
	mapper     rolemapper.Mapper
	repository repo.Repository
	authorizer authorization.Service
	locker     authority.Locker
	inspector  repo.DraftInspector
	recorder   rolemetadata.Recorder
}

var _ metadata.Operation = (*Operation)(nil)

func New(repository repo.Repository, authorizer authorization.Service, locker authority.Locker, inspector repo.DraftInspector, recorder rolemetadata.Recorder, mapper rolemapper.Mapper) metadata.Operation {
	return &Operation{
		mapper:     mapper,
		repository: repository,
		authorizer: authorizer,
		locker:     locker,
		inspector:  inspector,
		recorder:   recorder,
	}
}

func (service *Operation) write(ctx context.Context, code permission.Code, operation func(context.Context, principal.Principal) error) error {
	if utils.IsNull(ctx) {
		return principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) || utils.IsNull(service.locker) || utils.IsNull(service.inspector) || utils.IsNull(service.recorder) || utils.IsNull(service.mapper) || utils.IsNull(operation) {
		return authorization.ErrUnavailable
	}
	return service.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		if err := service.authorizer.Require(tx, code); err != nil {
			return err
		}
		return operation(tx, actor)
	})
}

func (service *Operation) CreateDraft(ctx context.Context, request dto.CreateDraft) (dto.Detail, error) {
	var result dto.Detail
	err := service.write(ctx, permission.RoleCreate, func(tx context.Context, actor principal.Principal) error {
		normalized, err := validator.NormalizeCreateDraft(request)
		if err != nil {
			return err
		}
		detail, err := service.repository.CreateDraft(tx, repo.Draft{
			TenantID:    actor.TenantID,
			ActorID:     actor.AccountID,
			Name:        normalized.Name,
			Description: normalized.Description,
			Personas:    normalized.Personas,
		})
		if err != nil {
			return err
		}
		result = service.mapper.ToDetail(detail)
		after, err := service.snapshot(tx, actor.TenantID, detail.Role.RoleID)
		if err != nil {
			return err
		}
		return service.recorder.Record(tx, nil, after)
	})
	if err != nil {
		return dto.Detail{}, err
	}
	return result, nil
}

func (service *Operation) UpdateMetadata(ctx context.Context, roleID string, request dto.UpdateMetadata) (dto.Detail, error) {
	var result dto.Detail
	err := service.write(ctx, permission.RoleUpdate, func(tx context.Context, actor principal.Principal) error {
		id, err := validator.NormalizeID(roleID)
		if err != nil {
			return err
		}
		normalized, err := validator.NormalizeUpdateMetadata(request)
		if err != nil {
			return err
		}
		if err := service.inspector.Require(tx, actor.TenantID, id, normalized.Version); err != nil {
			return err
		}
		before, err := service.snapshot(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		detail, err := service.repository.UpdateMetadata(tx, repo.MetadataUpdate{
			Draft: repo.Draft{
				TenantID:    actor.TenantID,
				ActorID:     actor.AccountID,
				Name:        normalized.Name,
				Description: normalized.Description,
				Personas:    normalized.Personas,
			},
			RoleID:  id,
			Version: normalized.Version,
		})
		if err != nil {
			return err
		}
		result = service.mapper.ToDetail(detail)
		after, err := service.snapshot(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		return service.recorder.Record(tx, &before, after)
	})
	if err != nil {
		return dto.Detail{}, err
	}
	return result, nil
}

func (service *Operation) snapshot(ctx context.Context, tenantID string, roleID string) (changed.Snapshot, error) {
	detail, err := service.repository.FindByID(ctx, tenantID, roleID)
	if err != nil {
		return changed.Snapshot{}, err
	}
	grants, err := service.repository.Permissions(ctx, tenantID, roleID)
	if err != nil {
		return changed.Snapshot{}, err
	}
	if utils.IsNotEqual(detail.Role.TenantID, tenantID) || utils.IsNotEqual(detail.Role.RoleID, roleID) || utils.IsNotEqual(grants.RoleID, roleID) || utils.IsNotEqual(detail.Role.Version, grants.Version) {
		return changed.Snapshot{}, repo.ErrVersionConflict
	}
	return changed.Snapshot{ID: roleID, Version: detail.Role.Version, Role: &changed.Role{Name: detail.Role.Name, Description: detail.Role.Description, Status: detail.Role.Status, Personas: append([]persona.Code{}, detail.Personas...), Permissions: append([]permission.Code{}, grants.Codes...)}}, nil
}
