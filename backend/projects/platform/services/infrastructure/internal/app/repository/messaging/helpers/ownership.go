package helpers

import (
	"context"
	"strings"

	"grovehub/libs/platform/scope"
	"grovehub/services/infrastructure/client/messaging/constants"
	clienthelpers "grovehub/services/infrastructure/internal/app/client/messaging/helpers"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

const (
	projectKey = "project-id"
	tenantKey = "tenant-id"
	levelKey = "scope-level"
)

// BindExecution derives ownership from the authenticated resource target,
// never from the caller's project or arbitrary message metadata.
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
	if event.EventID != "" {
		if claimed, exists := event.Metadata["event-id"]; exists && claimed != event.EventID {
			return dto.Event{}, scope.ErrDenied
		}
	}
	expected := map[string]string{
		projectKey: target.ProjectID,
		tenantKey: target.TenantID,
		levelKey: string(target.Level),
	}
	if source, ok := clienthelpers.Source(ctx); ok {
		expected[constants.ProducerSource] = source
	}
	metadata := make(map[string]string, len(event.Metadata)+len(expected))
	for key, value := range event.Metadata {
		// Scope headers have one canonical spelling. Reject case aliases,
		// rather than relying on a broker's header normalization.
		switch strings.ToLower(key) {
		case constants.ProducerSource:
			// Even a correctly spelled caller-supplied provenance header is
			// invalid without a source-bound adapter.
			source, bound := expected[constants.ProducerSource]
			if key != constants.ProducerSource || !bound || value != source {
				return dto.Event{}, scope.ErrDenied
			}
		case projectKey, tenantKey, levelKey, "event-id":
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
		metadata["event-id"] = event.EventID
	}
	event.Metadata = metadata
	return event, nil
}
