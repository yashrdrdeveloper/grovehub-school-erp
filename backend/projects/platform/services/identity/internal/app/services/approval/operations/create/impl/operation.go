package impl

import (
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	"grovehub/services/identity/internal/app/services/approval/operations/create/chain"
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

func New(runner chain.Runner, authorizer authorization.Service, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository) create.Operation {
	if utils.IsNull(runner) || utils.IsNull(authorizer) ||
		utils.IsNull(accounts) || utils.IsNull(roles) {
		return &Operation{}
	}

	return &Operation{
		chain:       runner,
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
