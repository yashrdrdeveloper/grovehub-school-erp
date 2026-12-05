package impl

import (
	protected "grovehub/services/identity/internal/app/controller/accountrole/protected"
	accountrolemapper "grovehub/services/identity/internal/app/mappers/accountrole"
	mapperimpl "grovehub/services/identity/internal/app/mappers/accountrole/impl"
	"grovehub/services/identity/internal/app/services/accountrole"
)

type Controller struct {
	service accountrole.Service
	mapper  accountrolemapper.Mapper
}

var _ protected.AccountRoleController = (*Controller)(nil)

func New(service accountrole.Service) protected.AccountRoleController {
	return &Controller{service: service, mapper: mapperimpl.New()}
}
