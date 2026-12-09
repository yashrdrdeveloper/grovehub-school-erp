package person

import (
	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type PersonValidator interface {
	CreateRules() coreannotation.ValidationRules[persondto.CreatePersonRequest]
	ResolveRules() coreannotation.ValidationRules[persondto.ResolvePersonRequest]
	UpdateRules() coreannotation.ValidationRules[persondto.UpdatePersonRequest]
	GetRules() coreannotation.ValidationRules[persondto.GetPersonByGIDRequest]
	DeactivateRules() coreannotation.ValidationRules[persondto.DeactivatePersonRequest]
	NormalizeSearch(request coresearch.Request) (coresearch.Query[string], coresearch.CursorPayload, error)
}
