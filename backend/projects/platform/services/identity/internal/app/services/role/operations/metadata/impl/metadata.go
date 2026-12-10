package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/rolepersona"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/role/operations/metadata"
	"grovehub/services/identity/internal/app/services/role/operations/metadata/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/role"
)

// Operation owns audited draft metadata mutations.
type Operation struct {
	mapper      rolemapper.Mapper
	repository  repo.Repository
	personas    rolepersona.Repository
	authorizer  authorization.Service
	locker      authority.Locker
	states      repo.StateLocker
	assignments accountrolerepo.RoleAssignmentCounter
	recorder    rolemetadata.Recorder
	validator   validator.Validator
}

var _ metadata.Operation = (*Operation)(nil)

func New(repository repo.Repository, personas rolepersona.Repository, authorizer authorization.Service, locker authority.Locker, states repo.StateLocker, assignments accountrolerepo.RoleAssignmentCounter, recorder rolemetadata.Recorder, mapper rolemapper.Mapper, validation validator.Validator) metadata.Operation {
	return &Operation{
		mapper:      mapper,
		repository:  repository,
		personas:    personas,
		authorizer:  authorizer,
		locker:      locker,
		states:      states,
		assignments: assignments,
		recorder:    recorder,
		validator:   validation,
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
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.personas) || utils.IsNull(service.authorizer) || utils.IsNull(service.locker) || utils.IsNull(service.states) || utils.IsNull(service.assignments) || utils.IsNull(service.recorder) || utils.IsNull(service.mapper) || utils.IsNull(service.validator) || utils.IsNull(operation) {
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
		detail, err := service.repository.CreateDraft(tx, helpers.Draft(actor, normalized.Name, normalized.Description))
		if err != nil {
			return err
		}
		for _, code := range normalized.Personas {
			if err := service.personas.Create(tx, entity.RolePersona{TenantID: actor.TenantID, RoleID: detail.Role.RoleID, PersonaCode: string(code)}); err != nil {
				return err
			}
		}
		detail, err = service.repository.FindByID(tx, actor.TenantID, detail.Role.RoleID)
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
		state, err := service.states.LockState(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		if state.Version != normalized.Version {
			return repo.ErrVersionConflict
		}
		if state.Status != domainconstants.RoleInactive {
			return repo.ErrLiveRole
		}
		assigned, err := service.assignments.CountForRole(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		if assigned != 0 {
			return repo.ErrLiveRole
		}
		before, err := helpers.Snapshot(tx, service.repository, actor.TenantID, id)
		if err != nil {
			return err
		}
		update := repo.MetadataUpdate{
			Draft:   helpers.Draft(actor, normalized.Name, normalized.Description),
			RoleID:  id,
			Version: normalized.Version,
		}
		detail, err := service.repository.UpdateMetadata(tx, update)
		if err != nil {
			return err
		}
		if err := service.personas.DeleteForRole(tx, actor.TenantID, id); err != nil {
			return err
		}
		for _, code := range normalized.Personas {
			if err := service.personas.Create(tx, entity.RolePersona{TenantID: actor.TenantID, RoleID: id, PersonaCode: string(code)}); err != nil {
				return err
			}
		}
		detail, err = service.repository.FindByID(tx, actor.TenantID, id)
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
