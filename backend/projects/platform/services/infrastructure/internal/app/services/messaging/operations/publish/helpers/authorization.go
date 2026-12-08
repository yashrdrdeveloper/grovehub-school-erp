package helpers

import (
	"context"
	"regexp"

	"grovehub/libs/platform/scope"
	client "grovehub/services/infrastructure/client/messaging"
	messagingconstants "grovehub/services/infrastructure/client/messaging/constants"
	ownership "grovehub/services/infrastructure/internal/app/repository/messaging/helpers"
)

var topicPattern = regexp.MustCompile(messagingconstants.TopicPattern)

// Authorize requires an exact provider-owned topic capability. It does not
// accept arbitrary NATS subjects, wildcards or caller-selected ownership.
func Authorize(ctx context.Context, topic string, payload []byte, metadata map[string]string) (client.Event, error) {
	if ctx == nil || ctx.Err() != nil || !topicPattern.MatchString(topic) || len(payload) == 0 {
		return client.Event{}, scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		execution.Capability != "messaging.publish."+topic ||
		(execution.PrincipalType != scope.Workload && execution.PrincipalType != scope.System) {
		return client.Event{}, scope.ErrDenied
	}
	return ownership.BindExecution(ctx, NewMessage(topic, payload, metadata))
}
