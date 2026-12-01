package helpers

import (
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/flows"
	"grovehub/services/infrastructure/client/messaging"
)

func Message(state *flows.Produce) messaging.Event {
	return messaging.Event{
		EventID: state.Envelope.EventID,
		Topic:   state.Topic,
		Payload: state.Event.Payload,
		Metadata: map[string]string{
			events.EventIDMetadata:       state.Envelope.EventID,
			events.EventTypeMetadata:     state.Envelope.EventType,
			events.ProjectIDMetadata:     state.Entry.ProjectID,
			events.TenantIDMetadata:      state.Entry.TenantID,
			events.SourceMetadata:        state.Entry.Source,
			events.CorrelationIDMetadata: state.Envelope.CorrelationID,
			events.CausationIDMetadata:   state.Envelope.CausationID,
		},
	}
}
