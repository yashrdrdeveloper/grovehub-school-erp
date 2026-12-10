package helpers

import (
	"context"
	"strings"

	"grovehub/libs/platform/scope"
	"grovehub/services/infrastructure/client/messaging/constants"
	clienthelpers "grovehub/services/infrastructure/internal/app/client/messaging/helpers"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

// BindExecution derives durable ownership and producer provenance from the trusted
// execution context and source-bound EventStore adapter.
func BindExecution(ctx context.Context, event dto.Event) (dto.Event, error) {
	if ctx == nil {
		return dto.Event{}, scope.ErrDenied
	}
	if err := ctx.Err(); err != nil {
		return dto.Event{}, err
	}
	execution, verified := scope.From(ctx)
	if !verified || scope.ValidateExecution(execution) != nil {
		return dto.Event{}, scope.ErrDenied
	}
	target := execution.Target
	if claimed, exists := event.Metadata[constants.EventID]; event.EventID != "" && exists && claimed != event.EventID {
		return dto.Event{}, scope.ErrDenied
	}
	expected := map[string]string{constants.ProjectID: target.ProjectID, constants.TenantID: target.TenantID, constants.ScopeLevel: string(target.Level)}
	if source, ok := clienthelpers.Source(ctx); ok {
		expected[constants.ProducerSource] = source
	}
	metadata := make(map[string]string, len(event.Metadata)+len(expected))
	for key, value := range event.Metadata {
		switch strings.ToLower(key) {
		case constants.ProducerSource:
			source, bound := expected[constants.ProducerSource]
			if key != constants.ProducerSource || !bound || value != source {
				return dto.Event{}, scope.ErrDenied
			}
		case constants.ProjectID, constants.TenantID, constants.ScopeLevel, constants.EventID:
			if key != strings.ToLower(key) {
				return dto.Event{}, scope.ErrDenied
			}
		}
		metadata[key] = value
	}
	for key, value := range expected {
		if claimed, exists := metadata[key]; exists && claimed != value {
			return dto.Event{}, scope.ErrDenied
		}
		if value != "" {
			metadata[key] = value
		} else {
			delete(metadata, key)
		}
	}
	if event.EventID != "" {
		metadata[constants.EventID] = event.EventID
	}
	event.Metadata = metadata
	return event, nil
}
