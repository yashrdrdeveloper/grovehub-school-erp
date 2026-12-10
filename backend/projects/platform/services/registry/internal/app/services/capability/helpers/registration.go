package helpers

import (
	"regexp"

	"github.com/google/uuid"
	"grovehub/services/registry/internal/app/services/capability/constants"
)

var capabilityCode = regexp.MustCompile(constants.CapabilityCodePattern)

func ValidCode(value string) bool { return capabilityCode.MatchString(value) }

func ValidWorkloadID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}
