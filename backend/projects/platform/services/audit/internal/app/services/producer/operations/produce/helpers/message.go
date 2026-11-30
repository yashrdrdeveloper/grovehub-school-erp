package helpers

import (
	"grovehub/services/audit/internal/app/services/producer/operations/produce/constants"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/flows"
	"grovehub/services/infrastructure/client/messaging"
)

func Message(state *flows.Produce) messaging.Event {
	return messaging.Event{
		EventID: state.Envelope.EventID,
		Topic:   state.Topic,
		Payload: state.Event.Payload,
		Metadata: map[string]string{
			constants.EventID:       state.Envelope.EventID,
			constants.EventType:     state.Envelope.EventType,
			constants.ProjectID:     state.Entry.ProjectID,
			constants.TenantID:      state.Entry.TenantID,
			constants.Source:        state.Entry.Source,
			constants.CorrelationID: state.Envelope.CorrelationID,
			constants.CausationID:   state.Envelope.CausationID,
		},
	}
}
