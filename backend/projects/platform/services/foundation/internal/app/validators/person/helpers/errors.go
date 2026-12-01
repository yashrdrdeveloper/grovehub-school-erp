package helpers

import (
	"errors"
	"strings"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	validationconstants "grovehub/services/foundation/internal/app/validators/person/constants"
)

func invalidPersonSearch() error {
	return coreerrors.NewError(personerror.InvalidPersonSearch)
}

func invalidPersonSearchCursor() error {
	return coreerrors.NewError(personerror.InvalidPersonSearchCursor)
}

func MapPersonDTOError(err error) error {
	var fieldError coreannotation.ValidationError
	if !errors.As(err, &fieldError) {
		return err
	}
	if utils.IsEqual(fieldError.Field, validationconstants.GIDParamField) {
		return coreerrors.NewError(personerror.InvalidPersonGID)
	}
	field := strings.TrimPrefix(fieldError.Field, validationconstants.RequestBodyPrefix)
	if strings.HasPrefix(field, validationconstants.ContactsPrefix) || utils.IsEqual(field, validationconstants.ContactsField) {
		return coreerrors.NewError(personerror.InvalidPersonContact)
	}
	return coreerrors.NewError(personerror.InvalidPersonRequest)
}
