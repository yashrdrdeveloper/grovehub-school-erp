// Package producer owns the event payloads published through Audit.
package producer

import "time"

// Event contains a versioned domain envelope. Audit validates the schema and
// owns subject selection and transactional outbox publication.
type Event struct {
	Type    string
	Payload []byte
}

// Activity describes an auditable operation owned by its publishing service. For versioned assets,
// supply AssetVersion and omit OccurrenceID; Audit derives the event identity.
// Otherwise generate OccurrenceID once per action and reuse it on retries.
// The owning service validates operation-specific business rules before publication.
type Activity struct {
	OccurrenceID string    `json:"occurrenceId"`
	TenantID     string    `json:"tenantId"`
	Source       string    `json:"source"`
	AssetType    string    `json:"assetType"`
	AssetID      string    `json:"assetId"`
	ActorID      string    `json:"actorId,omitempty"`
	PersonID     string    `json:"personId,omitempty"`
	AssetVersion int64     `json:"assetVersion,omitempty"`
	Operation    string    `json:"operation"`
	OccurredAt   time.Time `json:"occurredAt"`
}
