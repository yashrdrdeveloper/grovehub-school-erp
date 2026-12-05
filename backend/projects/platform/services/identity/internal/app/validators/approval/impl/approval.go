package impl

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/services/identity/internal/app/validators/approval"
)

// @Validator
type Validator struct{}

var _ approval.Validator = (*Validator)(nil)

func New() approval.Validator {
	return &Validator{}
}

func (*Validator) NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	return approval.NormalizeSearch(request)
}
