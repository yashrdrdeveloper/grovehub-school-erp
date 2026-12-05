// Package accountrole normalizes account-role identifiers and replacement requests.
package accountrole

import (
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
)

// Validator normalizes account-role inputs without granting mutation authority.
type Validator interface {
	NormalizeID(value string) (string, error)
	NormalizeReplace(request dto.Replace) (dto.Replace, error)
}

func NormalizeID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", repo.ErrInvalidAssignment
	}
	return id.String(), nil
}
