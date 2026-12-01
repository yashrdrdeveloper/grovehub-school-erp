package errors

import (
	stderrors "errors"

	"gorm.io/gorm"

	repositoryhelpers "grovehub/services/foundation/internal/app/repository/helpers/errors"

	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	repositorykeys "grovehub/services/foundation/internal/app/repository/constants/keys"
)

/** MapPersonWriteError translates known PostgreSQL constraint failures. */
func MapPersonWriteError(err error) error {
	if err == nil {
		return nil
	}
	if repositoryhelpers.IsUniqueViolation(err, repositorykeys.PersonIdempotencyKeyUniqueConstraint) {
		return repositoryerrors.ErrPersonIdempotencyKeyAlreadyExists
	}
	return err
}

// MapPersonReadError translates missing Person records without changing other errors.
func MapPersonReadError(err error) error {
	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		return repositoryerrors.ErrPersonNotFound
	}
	return err
}
