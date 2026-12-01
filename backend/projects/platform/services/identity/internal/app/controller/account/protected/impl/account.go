package impl

import (
	"grovehub/services/identity/internal/app/controller/account/protected"
	"grovehub/services/identity/internal/app/services/account"
)

type Controller struct {
	service account.Service
	catalog protected.RoleCatalog
	profile protected.PersonProfileReader
}

var _ protected.AccountController = (*Controller)(nil)

func New(service account.Service, catalog protected.RoleCatalog, profile protected.PersonProfileReader) protected.AccountController {
	return &Controller{service: service, catalog: catalog, profile: profile}
}
