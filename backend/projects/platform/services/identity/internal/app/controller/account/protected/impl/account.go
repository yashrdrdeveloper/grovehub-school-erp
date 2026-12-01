package impl

import (
	protected "grovehub/services/identity/internal/app/controller/account/protected"
	account "grovehub/services/identity/internal/app/services/account"
	profile "grovehub/services/identity/internal/app/services/account/operations/personprofile"
	roles "grovehub/services/identity/internal/app/services/account/operations/roles"
)

type Controller struct {
	service account.Service
	catalog *roles.Operation
	profile *profile.Operation
}

var _ protected.AccountController = (*Controller)(nil)

func New(service account.Service, catalogs ...*roles.Operation) protected.AccountController {
	controller := &Controller{service: service}
	if len(catalogs) == 1 {
		controller.catalog = catalogs[0]
	}
	return controller
}

func NewWithProfile(service account.Service, catalog *roles.Operation, operation *profile.Operation) protected.AccountController {
	return &Controller{service: service, catalog: catalog, profile: operation}
}
