package helpers

import (
	"strings"

	"grovehub/libs/core/utils"
)

// ValidBoundedText checks nonempty, byte-bounded text without normalizing it.
func ValidBoundedText(value string, maxBytes int) bool {
	return utils.IsNotEmpty(value) && len(value) <= maxBytes && strings.TrimSpace(value) == value
}
