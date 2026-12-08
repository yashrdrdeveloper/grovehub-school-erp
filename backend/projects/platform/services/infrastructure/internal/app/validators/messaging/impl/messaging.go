package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	messagingconstants "grovehub/services/infrastructure/client/messaging/constants"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	validator "grovehub/services/infrastructure/internal/app/validators/messaging"
	"regexp"
	"strings"
)

var validTopic = regexp.MustCompile(messagingconstants.TopicPattern)

type messagingValidator struct{}

func New() validator.Validator { return &messagingValidator{} }

func (validator *messagingValidator) EventRules() coreannotation.ValidationRules[dto.Event] {
	return coreannotation.ValidationRules[dto.Event]{
		Validate: func(event dto.Event) error {
			if event.EventID == "" || strings.TrimSpace(event.EventID) != event.EventID || !validTopic.MatchString(event.Topic) || len(event.Payload) == 0 {
				return errorcode.ErrInvalidMessage
			}
			return nil
		},
	}
}
