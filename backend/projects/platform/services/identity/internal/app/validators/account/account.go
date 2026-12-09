package account

import (
	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	accountdto "grovehub/services/identity/internal/app/dto/account"
)

// Validator exposes pure normalization and trusted SearchDetails query rules.
// Resource authorization remains in its owning service operation.
type Validator interface {
	CreateRules() coreannotation.ValidationRules[accountdto.Create]
	UpdateRules() coreannotation.ValidationRules[accountdto.Update]
	GetRules() coreannotation.ValidationRules[accountdto.GetRequest]
	Search(request coresearch.Request) (coresearch.Query[string], error)
}
