package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	get "grovehub/services/identity/internal/app/services/account/operations/get"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
	"grovehub/services/identity/internal/app/services/security/principal"
	accountvalidator "grovehub/services/identity/internal/app/validators/account"
)

type Service struct {
	accounts  accountrepo.Reader
	mapper    accountmapper.Mapper
	policy    routepolicy.Authorizer
	validator accountvalidator.Validator
}

var _ get.Operation = (*Service)(nil)

func New(accounts accountrepo.Reader, mapper accountmapper.Mapper, policy routepolicy.Authorizer, validator accountvalidator.Validator) get.Operation {
	return &Service{accounts: accounts, mapper: mapper, policy: policy, validator: validator}
}

func (op *Service) Execute(ctx context.Context, accountID string) (accountdto.Account, error) {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.policy) || utils.IsNull(op.validator) {
		return accountdto.Account{}, authorization.ErrUnavailable
	}
	if err := op.policy.Authorize(ctx, routepolicyconstants.AccountGet); err != nil {
		return accountdto.Account{}, err
	}
	request, err := coreannotation.Process(accountdto.GetRequest{Params: accountdto.ByID{AccountID: accountID}}, op.validator.GetRules())
	if err != nil {
		return accountdto.Account{}, err
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return accountdto.Account{}, err
	}
	if utils.IsNull(op.accounts) || utils.IsNull(op.mapper) {
		return accountdto.Account{}, authorization.ErrUnavailable
	}
	accountEntity, err := op.accounts.FindByID(ctx, request.Params.AccountID)
	if err != nil {
		return accountdto.Account{}, err
	}
	if utils.IsNull(accountEntity.TenantID) || utils.IsNotEqual(*accountEntity.TenantID, actor.TenantID) {
		return accountdto.Account{}, accountrepo.ErrNotFound
	}
	return op.mapper.ToResponse(accountEntity), nil
}
