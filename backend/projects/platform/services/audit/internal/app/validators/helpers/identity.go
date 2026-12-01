package helpers

import "grovehub/libs/core/utils"

// ValidOptionalIDs permits absent string IDs but rejects malformed supplied IDs.
func ValidOptionalIDs(values ...string) bool {
	for _, value := range values {
		if utils.IsNotEmpty(value) && utils.IsInvalidUUID(value) {
			return false
		}
	}

	return true
}

// ValidNullableIDs permits nil pointers but rejects even empty supplied IDs.
func ValidNullableIDs(values ...*string) bool {
	for _, value := range values {
		if utils.IsNotNull(value) && utils.IsInvalidUUID(*value) {
			return false
		}
	}

	return true
}
