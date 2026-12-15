package accountrole

import (
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole"
	serviceimpl "grovehub/services/identity/internal/app/services/accountrole/impl"
	getimpl "grovehub/services/identity/internal/app/services/accountrole/operations/get/impl"
	previewimpl "grovehub/services/identity/internal/app/services/accountrole/operations/preview/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	validatorimpl "grovehub/services/identity/internal/app/validators/accountrole/impl"
)

// New composes the account-role service using independently testable operations.
func New(repository repo.Repository, authorizer authorization.Service) accountrole.Service {
	validator := validatorimpl.NewAccountRoleValidator()
	return serviceimpl.New(
		getimpl.New(repository, authorizer, validator),
		previewimpl.New(repository, authorizer, validator),
	)
}
