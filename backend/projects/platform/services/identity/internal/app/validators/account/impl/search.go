package impl

import (
	coresearch "grovehub/libs/core/search"
	searchhelpers "grovehub/services/identity/internal/app/validators/account/helpers"
)

func (Validator) Search(request coresearch.Request) (coresearch.Query[string], error) {
	return searchhelpers.NormalizeSearch(request)
}
