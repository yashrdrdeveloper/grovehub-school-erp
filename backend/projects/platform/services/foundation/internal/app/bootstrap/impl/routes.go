package impl

import (
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/restricted/impl"
)

func newController(services services) restricted.PersonController {
	return controllerimpl.NewPersonController(services.person, services.validator)
}
