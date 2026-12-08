package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	"grovehub/services/identity/internal/app/repository/authority"
	repo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role/operations/metadata"
	"grovehub/services/identity/internal/app/services/role/operations/metadata/helpers"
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
	validator  validator.Validator
}

var _ metadata.Operation = (*Operation)(nil)

func New(repository repo.Repository, authorizer authorization.Service, locker authority.Locker, inspector repo.DraftInspector, recorder rolemetadata.Recorder, mapper rolemapper.Mapper, validation validator.Validator) metadata.Operation {
	return &Operation{
		mapper:     mapper,
		repository: repository,
		authorizer: authorizer,
		locker:     locker,
		inspector:  inspector,
		recorder:   recorder,
		validator:  validation,
	}
}

func (service *Operation) write(ctx context.Context, code authconstants.PermissionCode, operation func(context.Context, principal.Principal) error) error {
	if utils.IsNull(ctx) {
		return principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) || utils.IsNull(service.locker) || utils.IsNull(service.inspector) || utils.IsNull(service.recorder) || utils.IsNull(service.mapper) || utils.IsNull(service.validator) || utils.IsNull(operation) {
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
	err := service.write(ctx, authconstants.RoleCreate, func(tx context.Context, actor principal.Principal) error {
		normalized, err := coreannotation.Process(request, service.validator.CreateDraftRules())
		if err != nil {
			return err
		}
		detail, err := service.repository.CreateDraft(tx, helpers.Draft(actor, normalized.Name, normalized.Description, normalized.Personas))
		if err != nil {
			return err
		}
		result = service.mapper.ToDetail(detail)
		after, err := helpers.Snapshot(tx, service.repository, actor.TenantID, detail.Role.RoleID)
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
	err := service.write(ctx, authconstants.RoleUpdate, func(tx context.Context, actor principal.Principal) error {
		id, err := service.validator.NormalizeID(roleID)
		if err != nil {
			return err
		}
		normalized, err := coreannotation.Process(request, service.validator.UpdateMetadataRules())
		if err != nil {
			return err
		}
		if err := service.inspector.Require(tx, actor.TenantID, id, normalized.Version); err != nil {
			return err
		}
		before, err := helpers.Snapshot(tx, service.repository, actor.TenantID, id)
		if err != nil {
			return err
		}
		detail, err := service.repository.UpdateMetadata(tx, repo.MetadataUpdate{
			Draft:   helpers.Draft(actor, normalized.Name, normalized.Description, normalized.Personas),
			RoleID:  id,
			Version: normalized.Version,
		})
		if err != nil {
			return err
		}
		result = service.mapper.ToDetail(detail)
		after, err := helpers.Snapshot(tx, service.repository, actor.TenantID, id)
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
