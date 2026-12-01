package helpers

import "grovehub/libs/core/utils"

// MapResponses preserves nil collections for existing response contracts.
func MapResponses[T, R any](values []T, mapping func(T) R) []R {
	if utils.IsNull(values) {
		return nil
	}

	result := make([]R, 0, len(values))
	for _, value := range values {
		result = append(result, mapping(value))
	}

	return result
}
