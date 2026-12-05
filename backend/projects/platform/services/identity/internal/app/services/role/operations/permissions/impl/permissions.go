package impl

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	roledto "grovehub/services/identity/internal/app/dto/role"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role/helpers"
	"grovehub/services/identity/internal/app/services/role/operations/permissions"
	rolevalidator "grovehub/services/identity/internal/app/validators/role"
)

type Operation struct {
	repository rolerepo.PermissionReader
	authorizer authorization.Service
	validator  rolevalidator.Validator
}

var _ permissions.Operation = (*Operation)(nil)

func New(repository rolerepo.PermissionReader, authorizer authorization.Service, validator rolevalidator.Validator) permissions.Operation {
	return &Operation{repository: repository, authorizer: authorizer, validator: validator}
}

func (service *Operation) Permissions(ctx context.Context, roleID string) (roledto.PermissionSet, error) {
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.validator) {
		return roledto.PermissionSet{}, authorization.ErrUnavailable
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
