package impl

import (
	coresearch "grovehub/libs/core/search"
	searchhelpers "grovehub/services/identity/internal/app/validators/account/helpers"
)

func (validator Validator) Search(request coresearch.Request) (coresearch.Query[string], error) {
	if validator.normalizedSearch {
		return searchhelpers.NormalizeNormalizedSearch(request)
	}
	return searchhelpers.NormalizeSearch(request)
}
