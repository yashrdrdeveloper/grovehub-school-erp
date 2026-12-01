package impl

import (
	coresearch "grovehub/libs/core/search"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

func (validator *PersonValidator) NormalizeSearch(request coresearch.Request) (coresearch.Query[string], coresearch.CursorPayload, error) {
	return validatorhelpers.NormalizePersonSearchRequest(request)
}
