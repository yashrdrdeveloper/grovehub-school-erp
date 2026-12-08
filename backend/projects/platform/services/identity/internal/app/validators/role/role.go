// Package role defines the Role validator contract.
package role

import (
	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/role"
)

// Validator normalizes role inputs; authorization remains in the operation.
type Validator interface {
	NormalizeID(value string) (string, error)
	CreateDraftRules() coreannotation.ValidationRules[dto.CreateDraft]
	UpdateMetadataRules() coreannotation.ValidationRules[dto.UpdateMetadata]
	NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error)
}
