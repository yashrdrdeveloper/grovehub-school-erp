package helpers

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"grovehub/libs/core/utils"
	client "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/entity"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

var (
	projectionSource = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,79}$`)
	projectionToken  = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,127}$`)
)

func projectVersioned(kind string, raw []byte) (entity.Activity, error) {
	event, err := validationhelpers.DecodeEnvelope[client.Projection](raw, kind)
	if err != nil {
		return entity.Activity{}, err
	}

	data := event.Data
	if data.TenantID == "" || len(data.TenantID) > 128 || strings.TrimSpace(data.TenantID) != data.TenantID ||
		!projectionSource.MatchString(data.Source) || !strings.HasPrefix(kind, data.Source+".") ||
		!projectionToken.MatchString(data.AssetType) || !projectionToken.MatchString(data.Operation) ||
		data.AssetVersion < 1 {
		return entity.Activity{}, ErrInvalidEvent
	}

	for _, id := range []*string{data.ActorID, data.PersonID, data.SubjectAccountID} {
		if id != nil && utils.IsInvalidUUID(*id) {
			return entity.Activity{}, ErrInvalidEvent
		}
	}

	// Canonicalize object ordering without losing integer precision.
	var details map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data.Data))
	decoder.UseNumber()
	if !json.Valid(data.Data) || decoder.Decode(&details) != nil || details == nil {
		return entity.Activity{}, ErrInvalidEvent
	}
	projected, err := json.Marshal(details)
	if err != nil {
		return entity.Activity{}, ErrInvalidEvent
	}

	entry := entity.Activity{
		ProjectID:        event.ProjectID,
		SourceEventID:    event.EventID,
		TenantID:         data.TenantID,
		AssetType:        data.AssetType,
		AssetID:          event.AggregateID,
		AuditType:        kind,
		Operation:        data.Operation,
		Source:           data.Source,
		AssetVersion:     data.AssetVersion,
		ActorID:          data.ActorID,
		PersonID:         data.PersonID,
		SubjectAccountID: data.SubjectAccountID,
		Data:             projected,
		OccurredAt:       event.OccurredAt.UTC(),
	}

	return finalizeProjection(entry, versionedKey(entry), entry.ActorID, entry.PersonID, entry.SubjectAccountID, json.RawMessage(projected))
}
