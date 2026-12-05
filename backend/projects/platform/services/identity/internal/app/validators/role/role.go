// Package role normalizes role metadata, identifiers and search inputs.
package role

import (
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
)

func NormalizeID(value string) (string, error) {
	identifier, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(identifier, uuid.Nil) {
		return "", ErrInvalidID
	}
	return identifier.String(), nil
}
