package impl_test

import (
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	"grovehub/services/infrastructure/internal/app/validators/messaging/impl"
)

func TestValidateEventRejectsRawBrokerSubjects(t *testing.T) {
	validator := impl.New()
	for _, topic := range []string{"", ">", "*", "$JS.API.INFO", "orders.*", "topic space", "mailbox_changed"} {
		_, err := coreannotation.Process(dto.Event{EventID: "event-id", Topic: topic, Payload: []byte("data")}, validator.EventRules())
		if (err == nil) != (topic == "mailbox_changed") {
			t.Fatalf("unexpected validation result for %q: %v", topic, err)
		}
	}
}
