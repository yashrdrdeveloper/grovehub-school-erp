package errors

import (
	repositoryhelpers "grovehub/services/foundation/internal/app/repository/helpers/errors"

	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	repositorykeys "grovehub/services/foundation/internal/app/repository/constants/keys"
)

/** MapContactWriteError translates known PostgreSQL contact uniqueness failures. */
func MapContactWriteError(err error) error {
	if err == nil {
		return nil
	}
	if repositoryhelpers.IsUniqueViolation(err, repositorykeys.ContactTypeNormalizedValueUniqueConstraint) {
		return repositoryerrors.ErrContactAlreadyExists
	}
	return err
}
