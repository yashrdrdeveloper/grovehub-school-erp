package impl

import (
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	foundationservices "grovehub/services/foundation/internal/app/services/person"
	foundationvalidators "grovehub/services/foundation/internal/app/validators/person"
)

type PersonController struct {
	service   foundationservices.PersonService
	validator foundationvalidators.PersonValidator
}

var _ restricted.PersonController = (*PersonController)(nil)

func NewPersonController(service foundationservices.PersonService, validator foundationvalidators.PersonValidator) restricted.PersonController {
	return &PersonController{service: service, validator: validator}
}
