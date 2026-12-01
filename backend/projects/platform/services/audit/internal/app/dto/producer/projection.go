package producer

import "encoding/json"

// Projection is the normalized, redacted view of a versioned domain event.
// The owning service constructs it. Audit derives the asset and source-event
// identity from the validated envelope and verifies tenant and source authority.
type Projection struct {
	TenantID         string          `json:"tenantId"`
	Source           string          `json:"source"`
	AssetType        string          `json:"assetType"`
	Operation        string          `json:"operation"`
	AssetVersion     int64           `json:"assetVersion"`
	ActorID          *string         `json:"actorId,omitempty"`
	PersonID         *string         `json:"personId,omitempty"`
	SubjectAccountID *string         `json:"subjectAccountId,omitempty"`
	Data             json.RawMessage `json:"data"`
}
