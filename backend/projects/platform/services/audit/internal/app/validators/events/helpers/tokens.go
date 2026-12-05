package helpers

import (
	"regexp"

	coreevents "grovehub/libs/core/events"
	"grovehub/services/audit/internal/app/validators/events/constants"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
)

var (
	sourcePattern    = regexp.MustCompile(constants.SourcePattern)
	tokenPattern     = regexp.MustCompile(constants.ActivityTokenPattern)
	eventTypePattern = regexp.MustCompile(constants.EventTypePattern)
)

func ValidSource(value string) bool {
	return sourcePattern.MatchString(value)
}

func ValidActivityToken(value string) bool {
	return tokenPattern.MatchString(value)
}

func ValidEventType(value string) bool {
	return value == coreevents.AuditActivityEventType && len(value) <= constants.MaxEventTypeBytes && eventTypePattern.MatchString(value)
}

func ValidTenantID(value string) bool {
	return validationhelpers.ValidBoundedText(value, constants.MaxTenantBytes)
}
