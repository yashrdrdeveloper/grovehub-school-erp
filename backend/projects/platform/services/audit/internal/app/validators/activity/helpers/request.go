package helpers

import (
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/activity"
)

func ValidateRequest(input dto.SearchRequest) error {
	_, err := Normalize(input.RequestBody)
	return err
}

func InvalidDTO(error) error {
	return definitions.ErrInvalidSearch
}
