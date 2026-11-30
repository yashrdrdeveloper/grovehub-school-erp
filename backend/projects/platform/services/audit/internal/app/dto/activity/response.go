package activity

import (
	"encoding/json"
	"time"

	coresearch "grovehub/libs/core/search"
)

// ActivityResponse exposes only the existing public activity fields.
type ActivityResponse struct {
	AuditID          string          `json:"auditId"`
	SourceEventID    string          `json:"sourceEventId"`
	AssetType        string          `json:"assetType"`
	AssetID          string          `json:"assetId"`
	AuditType        string          `json:"auditType"`
	Operation        string          `json:"operation"`
	Source           string          `json:"source"`
	OccurrenceID     *string         `json:"occurrenceId,omitempty"`
	AssetVersion     int64           `json:"assetVersion"`
	ActorID          *string         `json:"actorId,omitempty"`
	SubjectAccountID *string         `json:"subjectAccountId,omitempty"`
	PersonID         *string         `json:"personId,omitempty"`
	Data             json.RawMessage `json:"data"`
	OccurredAt       time.Time       `json:"occurredAt"`
	IngestedAt       time.Time       `json:"ingestedAt"`
}

type Page = coresearch.Result[ActivityResponse]
