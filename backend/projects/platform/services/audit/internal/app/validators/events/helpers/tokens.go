package helpers

import (
	"regexp"
	"strings"

	"grovehub/services/audit/internal/app/validators/events/constants"
)

var (
	sourcePattern = regexp.MustCompile(constants.SourcePattern)
	tokenPattern = regexp.MustCompile(constants.ActivityTokenPattern)
	eventTypePattern = regexp.MustCompile(constants.EventTypePattern)
)

func ValidSource(value string) bool {
	return sourcePattern.MatchString(value)
}

func ValidActivityToken(value string) bool {
	return tokenPattern.MatchString(value)
}

func ValidEventType(value string) bool {
	return len(value) <= constants.MaxEventTypeBytes && eventTypePattern.MatchString(value)
}

func ValidTenantID(value string) bool {
	return value != "" && len(value) <= constants.MaxTenantBytes && strings.TrimSpace(value) == value
}
