package approval

import coresearch "grovehub/libs/core/search"

// Validator normalizes approval search requests before repository access.
type Validator interface {
	NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error)
}
