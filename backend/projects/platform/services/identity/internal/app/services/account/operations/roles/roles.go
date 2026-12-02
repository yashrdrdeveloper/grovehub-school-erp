package roles

import (
	"context"

	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	reader role.CatalogReader
	policy *routepolicy.Policy
}

func New(reader role.CatalogReader, policy *routepolicy.Policy) *Operation {
	return &Operation{reader: reader, policy: policy}
}

func (operation *Operation) Execute(ctx context.Context) ([]accountdto.Role, error) {
	if operation.policy == nil {
		return nil, authorization.ErrUnavailable
	}
	if err := operation.policy.Authorize(ctx, "GET /identity/protected/accounts/roles"); err != nil {
		return nil, err
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if operation.reader == nil {
		return nil, authorization.ErrUnavailable
	}
	return operation.reader.ListActive(ctx, actor.TenantID)
}
