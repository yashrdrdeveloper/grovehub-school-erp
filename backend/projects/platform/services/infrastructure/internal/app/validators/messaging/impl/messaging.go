package impl

import (
    "regexp"
    "strings"
    errorcode "grovehub/services/infrastructure/internal/app/constants/error"
    dto "grovehub/services/infrastructure/internal/app/dto/messaging"
    validator "grovehub/services/infrastructure/internal/app/validators/messaging"
)

var validTopic = regexp.MustCompile("^[a-z][a-z0-9_]{0,127}$")

type messagingValidator struct{}

func New() validator.Validator { return &messagingValidator{} }

func (validator *messagingValidator) ValidateEvent(event dto.Event) error {
    if event.EventID == "" || strings.TrimSpace(event.EventID) != event.EventID || !validTopic.MatchString(event.Topic) || len(event.Payload) == 0 { return errorcode.ErrInvalidMessage }
    return nil
}
