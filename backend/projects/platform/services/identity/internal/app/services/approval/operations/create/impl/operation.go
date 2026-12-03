package impl

import (
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	"grovehub/services/identity/internal/app/services/approval/operations/create/chain"
	chainimpl "grovehub/services/identity/internal/app/services/approval/operations/create/chain/impl"
	strategyimpl "grovehub/services/identity/internal/app/services/approval/operations/create/strategies/impl"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Operation struct {
	chain       chain.Runner
	authorizer  authorization.Service
	accounts    accountrepo.Reader
	roles       rolerepo.Repository
	assignments accountrole.Repository
}

var _ create.Operation = (*Operation)(nil)

func New(repository repo.Repository, locker authority.Locker, authorizer authorization.Service, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository) create.Operation {
	if utils.IsNull(repository) || utils.IsNull(locker) || utils.IsNull(authorizer) ||
		utils.IsNull(accounts) || utils.IsNull(roles) {
		return &Operation{}
	}

	return &Operation{
		chain:       chainimpl.New(locker, strategyimpl.New(repository, authorizer)),
		authorizer:  authorizer,
		accounts:    accounts,
		roles:       roles,
		assignments: assignments,
	}
}

func (operation *Operation) available() bool {
	return utils.IsNotNull(operation) && utils.IsNotNull(operation.chain) &&
		utils.IsNotNull(operation.authorizer) && utils.IsNotNull(operation.accounts) && utils.IsNotNull(operation.roles)
}
