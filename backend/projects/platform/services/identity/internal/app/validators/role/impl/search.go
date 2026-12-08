package impl

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/services/identity/internal/app/validators/role/helpers"
)

func (*RoleValidator) NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	return helpers.NormalizeSearch(request)
}
