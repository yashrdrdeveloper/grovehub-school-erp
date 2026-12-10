package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	roledto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/entity"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	authservice "grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/role/helpers"
	"grovehub/services/identity/internal/app/services/role/operations/permissions"
	rolevalidator "grovehub/services/identity/internal/app/validators/role"
)

type Operation struct {
	repository  rolerepo.PermissionReader
	authorizer  authservice.Service
	validator   rolevalidator.Validator
	guard       authority.Guard
	states      rolerepo.StateLocker
	assignments accountrolerepo.RoleAssignmentCounter
	catalog     permissionrepo.TenantCatalogReader
	grants      rolepermissionrepo.Repository
	versions    rolerepo.DraftPermissionVersionWriter
}

var _ permissions.Operation = (*Operation)(nil)

func New(repository rolerepo.PermissionReader, authorizer authservice.Service, validator rolevalidator.Validator, guard authority.Guard, states rolerepo.StateLocker, assignments accountrolerepo.RoleAssignmentCounter, catalog permissionrepo.TenantCatalogReader, grants rolepermissionrepo.Repository, versions rolerepo.DraftPermissionVersionWriter) permissions.Operation {
	return &Operation{repository: repository, authorizer: authorizer, validator: validator, guard: guard, states: states, assignments: assignments, catalog: catalog, grants: grants, versions: versions}
}

func (service *Operation) Permissions(ctx context.Context, roleID string) (roledto.PermissionSet, error) {
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.validator) {
		return roledto.PermissionSet{}, authservice.ErrUnavailable
	}
	actor, err := helpers.Authorize(ctx, service.authorizer, authconstants.RolePermissionView)
	if err != nil {
		return roledto.PermissionSet{}, err
	}
	roleID, err = service.validator.NormalizeID(roleID)
	if err != nil {
		return roledto.PermissionSet{}, err
	}
	set, err := service.repository.Permissions(ctx, actor.TenantID, roleID)
	if err != nil {
		return roledto.PermissionSet{}, err
	}
	return roledto.PermissionSet{RoleID: set.RoleID, Version: set.Version, Codes: append([]authconstants.PermissionCode{}, set.Codes...)}, nil
}

func (service *Operation) ReplaceDraftPermissions(ctx context.Context, update rolerepo.DraftPermissionUpdate) (rolerepo.PermissionSet, error) {
	update, err := helpers.NormalizePermissionUpdate(update)
	if err != nil {
		return rolerepo.PermissionSet{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.guard) || utils.IsNull(service.states) || utils.IsNull(service.assignments) || utils.IsNull(service.catalog) || utils.IsNull(service.grants) || utils.IsNull(service.versions) {
		return rolerepo.PermissionSet{}, authservice.ErrUnavailable
	}
	var result rolerepo.PermissionSet
	err = service.guard.Run(ctx, update.TenantID, func(tx context.Context) error {
		state, err := service.states.LockState(tx, update.TenantID, update.RoleID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(state.Version, update.Version) {
			return rolerepo.ErrVersionConflict
		}
		if utils.IsNotEqual(state.Status, domainconstants.RoleInactive) {
			return rolerepo.ErrLiveRole
		}
		assigned, err := service.assignments.CountForRole(tx, update.TenantID, update.RoleID)
		if err != nil {
			return err
		}
		if assigned != 0 {
			return rolerepo.ErrLiveRole
		}
		current, err := service.repository.Permissions(tx, update.TenantID, update.RoleID)
		if err != nil {
			return err
		}
		if _, valid := authhelpers.DelegationSet(current.Codes); !valid {
			return rolerepo.ErrInvalidPermissions
		}
		ids, err := helpers.ResolveTenantPermissionIDs(tx, update.TenantID, update.Codes, service.catalog)
		if err != nil {
			return err
		}
		if slices.Equal(current.Codes, update.Codes) {
			result = current
			return nil
		}
		actor := update.ActorID
		entries := make([]entity.RolePermission, 0, len(ids))
		for _, id := range ids {
			entries = append(entries, entity.RolePermission{TenantID: update.TenantID, RoleID: update.RoleID, PermissionID: id, GrantedBy: &actor})
		}
		if err := service.grants.Replace(tx, update.TenantID, update.RoleID, entries); err != nil {
			return err
		}
		if err := service.versions.AdvancePermissionVersion(tx, update); err != nil {
			return err
		}
		result, err = service.repository.Permissions(tx, update.TenantID, update.RoleID)
		return err
	})
	if err != nil {
		return rolerepo.PermissionSet{}, err
	}
	return result, nil
}
