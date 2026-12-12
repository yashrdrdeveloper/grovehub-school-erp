package impl

import (
	"context"
	"encoding/json"
	"errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	client "grovehub/services/infrastructure/client/messaging"
	clientconstants "grovehub/services/infrastructure/client/messaging/constants"
	"grovehub/services/infrastructure/internal/app/repository/messaging"
	published "grovehub/services/infrastructure/internal/app/services/replaysource/operations/published"
	"strings"
)

type PublishedOperation struct{ repository messaging.Repository }

var _ published.Operation = (*PublishedOperation)(nil)

func New(repo messaging.Repository) *PublishedOperation { return &PublishedOperation{repository: repo} }

func (operation *PublishedOperation) Published(ctx context.Context, projectID, tenantID, eventID string) (client.Event, error) {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(operation) || utils.IsNull(operation.repository) || utils.ValidateUUID(projectID) != nil || tenantID == "" || len(tenantID) > 128 || strings.TrimSpace(tenantID) != tenantID || eventID == "" || strings.TrimSpace(eventID) != eventID {
		return client.Event{}, client.ErrReplayUnavailable
	}
	row, err := operation.repository.Published(ctx, projectID, tenantID, eventID)
	if errors.Is(err, messaging.ErrNotFound) {
		return client.Event{}, client.ErrReplayUnavailable
	}
	if err != nil {
		return client.Event{}, err
	}
	var metadata map[string]string
	if err := json.Unmarshal(row.Metadata, &metadata); err != nil {
		return client.Event{}, err
	}
	if metadata[clientconstants.ScopeLevel] != string(scope.Tenant) || metadata[clientconstants.ProjectID] != projectID || metadata[clientconstants.TenantID] != tenantID || metadata[clientconstants.EventID] != eventID {
		return client.Event{}, client.ErrReplayUnavailable
	}
	return client.Event{EventID: row.EventID, Topic: row.Topic, Payload: row.Payload, Metadata: metadata}, nil
}
