package impl

import (
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/validators/role"
)

// @Validator
type Validator struct{}

var _ role.Validator = (*Validator)(nil)

func New() role.Validator {
	return &Validator{}
}

func (*Validator) NormalizeID(value string) (string, error) {
	return role.NormalizeID(value)
}

func (*Validator) NormalizeCreateDraft(request dto.CreateDraft) (dto.CreateDraft, error) {
	return role.NormalizeCreateDraft(request)
}

func (*Validator) NormalizeUpdateMetadata(request dto.UpdateMetadata) (dto.UpdateMetadata, error) {
	return role.NormalizeUpdateMetadata(request)
}

func (*Validator) NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	return role.NormalizeSearch(request)
}
