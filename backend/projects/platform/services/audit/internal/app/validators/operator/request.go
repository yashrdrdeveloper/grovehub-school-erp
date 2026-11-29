package operator

import (
	coreerrors "grovehub/libs/core/errors"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/operator"
)

func ValidateWrite(input dto.WriteRequest) error {
	return validate(ValidActivity(input.RequestBody), definitions.OperatorInvalid)
}



func ValidateSearch(input dto.SearchRequest) error {
	return validate(ValidSearch(input.RequestBody), definitions.OperatorInvalid)
}



func validate(valid bool, definition coreerrors.Definition) error {
	if !valid {
		return coreerrors.NewError(definition)
	}
	return nil
}
