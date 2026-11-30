package helpers

import (
	"context"
	"encoding/json"
	"time"

	"grovehub/services/audit/internal/app/entity"
)

func projectInvitation(_ context.Context, raw []byte) (entity.Activity, error) {
	event, err := eventValidator.Invitation(raw)
	if err != nil {
		return entity.Activity{}, err
	}

	data := event.Data
	// Persist only delivery metadata. Tenant ownership is stored separately.
	projected, err := json.Marshal(struct {
		AccountID     string     `json:"accountId"`
		Purpose       string     `json:"purpose"`
		Operation     string     `json:"operation"`
		Attempt       int        `json:"attempt"`
		Reason        string     `json:"reason,omitempty"`
		NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
	}{
		AccountID: data.AccountID,
		Purpose: data.Purpose,
		Operation: data.Operation,
		Attempt: data.Attempt,
		Reason: data.Reason,
		NextAttemptAt: data.NextAttemptAt,
	})
	if err != nil {
		return entity.Activity{}, ErrInvalidEvent
	}

	entry := entity.Activity{
		ProjectID:        event.ProjectID,
		SourceEventID:    event.EventID,
		TenantID:         data.TenantID,
		AssetType:        "INVITATION",
		AssetID:          event.AggregateID,
		AuditType:        event.EventType,
		Operation:        data.Operation,
		Source:           "identity",
		AssetVersion:     int64(data.Attempt) + 1,
		SubjectAccountID: &data.AccountID,
		Data:             projected,
		OccurredAt:       event.OccurredAt.UTC(),
	}

	return finalizeProjection(entry, versionedKey(entry), json.RawMessage(projected))
}
