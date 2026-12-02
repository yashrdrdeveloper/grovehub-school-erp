package impl

import (
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Service struct {
	repository  repo.Repository
	locker      authority.Locker
	authorizer  authorization.Service
	snapshots   authrepo.Repository
	accounts    accountrepo.Reader
	roles       rolerepo.Repository
	assignments accountrole.Repository
}

var _ approval.Service = (*Service)(nil)

func New(repository repo.Repository, locker authority.Locker, authorizer authorization.Service, snapshots authrepo.Repository, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository) approval.Service {
	return &Service{repository: repository, locker: locker, authorizer: authorizer, snapshots: snapshots, accounts: accounts, roles: roles, assignments: assignments}
}

func (service *Service) available() bool {
	return service.repository != nil && service.locker != nil && service.authorizer != nil && service.snapshots != nil && service.accounts != nil && service.roles != nil
}
