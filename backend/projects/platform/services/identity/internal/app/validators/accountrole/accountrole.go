// Package accountrole normalizes account-role identifiers and replacement requests.
package accountrole

import (
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
)

func NormalizeID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", repo.ErrInvalidAssignment
	}
	return id.String(), nil
}
