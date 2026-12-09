package impl

import (
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	"grovehub/services/identity/internal/app/services/approval/operations/create/chain"
	"grovehub/services/identity/internal/app/services/authorization"
	validator "grovehub/services/identity/internal/app/validators/approval"
)

type Operation struct {
	chain       chain.Runner
	authorizer  authorization.Service
	accounts    accountrepo.Reader
	roles       rolerepo.Repository
	assignments accountrole.Repository
	validator   validator.Validator
}

var _ create.Operation = (*Operation)(nil)

func New(runner chain.Runner, authorizer authorization.Service, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository, validation validator.Validator) create.Operation {
	if utils.IsNull(runner) || utils.IsNull(authorizer) ||
		utils.IsNull(accounts) || utils.IsNull(roles) || utils.IsNull(validation) {
		return &Operation{}
	}

	return &Operation{
		chain:       runner,
		authorizer:  authorizer,
		accounts:    accounts,
		roles:       roles,
		assignments: assignments,
		validator:   validation,
	}
}

func (operation *Operation) available() bool {
	return utils.IsNotNull(operation) && utils.IsNotNull(operation.chain) &&
		utils.IsNotNull(operation.authorizer) && utils.IsNotNull(operation.accounts) && utils.IsNotNull(operation.roles) &&
		utils.IsNotNull(operation.validator)
}
