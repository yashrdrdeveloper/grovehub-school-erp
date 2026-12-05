// Package role normalizes role metadata, identifiers and search inputs.
package role

import (
	"github.com/google/uuid"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/role"
)

// Validator normalizes role inputs; authorization remains in the operation.
type Validator interface {
	NormalizeID(value string) (string, error)
	NormalizeCreateDraft(request dto.CreateDraft) (dto.CreateDraft, error)
	NormalizeUpdateMetadata(request dto.UpdateMetadata) (dto.UpdateMetadata, error)
	NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error)
}

func NormalizeID(value string) (string, error) {
	identifier, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(identifier, uuid.Nil) {
		return "", ErrInvalidID
	}
	return identifier.String(), nil
}
