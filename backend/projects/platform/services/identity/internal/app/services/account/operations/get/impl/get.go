package impl

import (
	"context"

	"grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	get "grovehub/services/identity/internal/app/services/account/operations/get"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Service struct {
	accounts accountrepo.Reader
	mapper   accountmapper.Mapper
}

var _ get.Operation = (*Service)(nil)

func New(accounts accountrepo.Reader, mapper accountmapper.Mapper) get.Operation {
	return &Service{accounts: accounts, mapper: mapper}
}

func (op *Service) Execute(ctx context.Context, accountID string) (accountdto.Account, error) {
	if utils.IsNull(ctx) {
		return accountdto.Account{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return accountdto.Account{}, err
	}
	if utils.IsNull(op) || utils.IsNull(op.accounts) || utils.IsNull(op.mapper) {
		return accountdto.Account{}, authorization.ErrUnavailable
	}
	accountEntity, err := op.accounts.FindByID(ctx, accountID)
	if err != nil {
		return accountdto.Account{}, err
	}
	if utils.IsNull(accountEntity.TenantID) || utils.IsNotEqual(*accountEntity.TenantID, actor.TenantID) {
		return accountdto.Account{}, accountrepo.ErrNotFound
	}
	return op.mapper.ToResponse(accountEntity), nil
}
