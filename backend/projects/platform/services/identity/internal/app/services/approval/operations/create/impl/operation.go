package impl

import (
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Operation struct {
	repository  repo.Repository
	locker      authority.Locker
	authorizer  authorization.Service
	accounts    accountrepo.Reader
	roles       rolerepo.Repository
	assignments accountrole.Repository
}

var _ create.Operation = (*Operation)(nil)

func New(repository repo.Repository, locker authority.Locker, authorizer authorization.Service, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository) create.Operation {
	return &Operation{repository: repository, locker: locker, authorizer: authorizer, accounts: accounts, roles: roles, assignments: assignments}
}

func (operation *Operation) available() bool {
	return operation.repository != nil && operation.locker != nil && operation.authorizer != nil && operation.accounts != nil && operation.roles != nil
}
