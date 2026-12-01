package helpers

import (
	"errors"

	coreerrors "grovehub/libs/core/errors"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
)

// MapUpdateError preserves Person mutation error codes across operations.
func MapUpdateError(gid string, err error, mapper foundationmappers.PersonMapper) error {
	switch {
	case errors.Is(err, repositoryerrors.ErrPersonNotFound):
		return coreerrors.NewErrorWithMetadata(personerror.PersonNotFound, mapper.ToPersonErrorMetadata(gid))
	case errors.Is(err, repositoryerrors.ErrContactAlreadyExists):
		return coreerrors.NewError(personerror.PersonContactConflict)
	case errors.Is(err, repositoryerrors.ErrPersonVersionConflict):
		return coreerrors.NewErrorWithMetadata(personerror.PersonConcurrentModification, mapper.ToPersonErrorMetadata(gid))
	default:
		return coreerrors.WrapWithMetadata(personerror.PersonUpdateFailed, err, mapper.ToPersonErrorMetadata(gid))
	}
}
