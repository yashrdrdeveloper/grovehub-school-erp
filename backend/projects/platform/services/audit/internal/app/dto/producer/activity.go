package producer

import "time"

// Activity describes an auditable operation owned by its publishing service. For versioned assets,
// supply AssetVersion and omit OccurrenceID; Audit derives the event identity.
// Otherwise generate OccurrenceID once per action and reuse it on retries.
// The owning service validates operation-specific business rules before publication.
type Activity struct {
	OccurrenceID     string    `json:"occurrenceId"`
	TenantID         string    `json:"tenantId"`
	Source           string    `json:"source"`
	AssetType        string    `json:"assetType"`
	AssetID          string    `json:"assetId"`
	ActorID          string    `json:"actorId,omitempty"`
	PersonID         string    `json:"personId,omitempty"`
	// SubjectAccountID is assigned by the owning publication policy.
	SubjectAccountID string    `json:"subjectAccountId,omitempty"`
	AssetVersion     int64     `json:"assetVersion,omitempty"`
	Operation        string    `json:"operation"`
	OccurredAt       time.Time `json:"occurredAt"`
}
