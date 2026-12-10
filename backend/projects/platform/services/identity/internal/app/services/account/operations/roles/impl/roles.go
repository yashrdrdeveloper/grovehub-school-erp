package impl

import (
	"context"

	"grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/account/operations/roles"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	reader role.CatalogReader
	policy routepolicy.Authorizer
}

var _ roles.Operation = (*Operation)(nil)

func New(reader role.CatalogReader, policy routepolicy.Authorizer) roles.Operation {
	return &Operation{reader: reader, policy: policy}
}

func (operation *Operation) Execute(ctx context.Context) ([]accountdto.Role, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.policy) {
		return nil, authorization.ErrUnavailable
	}
	if err := operation.policy.Authorize(ctx, routepolicyconstants.AccountRoles); err != nil {
		return nil, err
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if utils.IsNull(operation.reader) {
		return nil, authorization.ErrUnavailable
	}
	return operation.reader.ListActive(ctx, actor.TenantID)
}
