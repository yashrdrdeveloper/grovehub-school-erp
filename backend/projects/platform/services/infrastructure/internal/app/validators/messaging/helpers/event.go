package helpers

import (
	"regexp"
	"strings"

	messagingconstants "grovehub/services/infrastructure/client/messaging/constants"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/app/dto/messaging"
)

var topicPattern = regexp.MustCompile(messagingconstants.TopicPattern)

func ValidateEvent(event messaging.Event) error {
	if event.EventID == "" || strings.TrimSpace(event.EventID) != event.EventID || !topicPattern.MatchString(event.Topic) || len(event.Payload) == 0 {
		return errorcode.ErrInvalidMessage
	}
	return nil
}
