package impl

import (
	"grovehub/services/foundation/internal/app/controller/person/protected"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/protected/impl"
)

func newController(services services) protected.PersonController {
	return controllerimpl.NewPersonController(services.person, services.validator)
}
