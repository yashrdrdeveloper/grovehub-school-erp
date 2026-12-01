package helpers

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/entity"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
)

func ensureContactsBelongToPerson(ctx context.Context, gid string, contacts []entity.Contact, contactRepository contactrepository.ContactRepository, mapper foundationmappers.PersonMapper) error {
	if utils.IsEmpty(contacts) {
		return nil
	}
	gids, err := contactRepository.FindPersonGIDsByContacts(ctx, contacts)
	if err != nil {
		return coreerrors.WrapWithMetadata(
			personerror.PersonReadFailed,
			err,
			mapper.ToPersonErrorMetadata(gid),
		)
	}
	for _, matchedGID := range gids {
		if utils.IsNotEqual(matchedGID, gid) {
			return coreerrors.NewError(personerror.PersonContactConflict)
		}
	}
	return nil
}
