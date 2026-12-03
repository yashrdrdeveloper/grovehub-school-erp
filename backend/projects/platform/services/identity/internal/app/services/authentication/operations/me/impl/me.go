package impl

import (
	"context"
	"grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	me "grovehub/services/identity/internal/app/services/authentication/operations/me"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Service struct {
	accounts accountrepo.Reader
	mapper   accountmapper.Mapper
}

var _ me.Operation = (*Service)(nil)

func New(accounts accountrepo.Reader, mapper accountmapper.Mapper) me.Operation {
	return &Service{accounts: accounts, mapper: mapper}
}

func (op *Service) Execute(ctx context.Context) (accountdto.Account, error) {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.accounts) || utils.IsNull(op.mapper) {
		return accountdto.Account{}, principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return accountdto.Account{}, err
	}
	account, err := op.accounts.FindByID(ctx, actor.AccountID)
	if err != nil {
		return accountdto.Account{}, err
	}
	return op.mapper.ToResponse(account), nil
}
