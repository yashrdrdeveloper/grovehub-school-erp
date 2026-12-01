package helpers

import (
	coreerrors "grovehub/libs/core/errors"
	coreutils "grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
)

// NormalizeGID returns the canonical UUIDv7 used in repository queries.
func NormalizeGID(gid string) (string, error) {
	normalized, err := coreutils.NormalizeUUIDv7(gid)
	if err != nil {
		return "", coreerrors.NewError(personerror.InvalidPersonGID)
	}
	return normalized, nil
}

func ValidateGID(gid string) error {
	_, err := NormalizeGID(gid)
	return err
}
