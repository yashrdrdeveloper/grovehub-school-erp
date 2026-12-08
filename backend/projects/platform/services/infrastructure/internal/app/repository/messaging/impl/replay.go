package impl

import (
	"context"
	"encoding/json"
	"errors"
	"grovehub/services/infrastructure/client/messaging/constants"
	messagingconstants "grovehub/services/infrastructure/internal/app/constants/domain"
	"strings"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	client "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/internal/app/entity"
	repositoryconstants "grovehub/services/infrastructure/internal/app/repository/messaging/constants"
)

type replaySource struct {
	db *gorm.DB
}

func NewReplaySource(db *gorm.DB) client.ReplaySource {
	return &replaySource{db: db}
}

func (source *replaySource) Published(ctx context.Context, projectID, tenantID, eventID string) (client.Event, error) {
	if ctx == nil || ctx.Err() != nil || source.db == nil || utils.ValidateUUID(projectID) != nil ||
		tenantID == "" || len(tenantID) > 128 || strings.TrimSpace(tenantID) != tenantID ||
		eventID == "" || strings.TrimSpace(eventID) != eventID {
		return client.Event{}, client.ErrReplayUnavailable
	}

	var row entity.Messaging
	err := source.db.WithContext(ctx).
		Select(repositoryconstants.ReplaySentEventProjection).
		Where(repositoryconstants.ReplaySentEventCondition,
			eventID, messagingconstants.MessagingSent, projectID, tenantID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return client.Event{}, client.ErrReplayUnavailable
	}
	if err != nil {
		return client.Event{}, err
	}
	var metadata map[string]string
	if err := json.Unmarshal(row.Metadata, &metadata); err != nil {
		return client.Event{}, err
	}
	if metadata[constants.ScopeLevel] != repositoryconstants.TenantScopeLevel || metadata[constants.ProjectID] != projectID ||
		metadata[constants.TenantID] != tenantID || metadata[constants.EventID] != eventID {
		return client.Event{}, client.ErrReplayUnavailable
	}
	return client.Event{EventID: row.EventID, Topic: row.Topic, Payload: row.Payload, Metadata: metadata}, nil
}
