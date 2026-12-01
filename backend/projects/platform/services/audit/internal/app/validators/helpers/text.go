package helpers

import "strings"

// ValidBoundedText checks nonempty, byte-bounded text without normalizing it.
func ValidBoundedText(value string, maxBytes int) bool {
	return value != "" && len(value) <= maxBytes && strings.TrimSpace(value) == value
}
