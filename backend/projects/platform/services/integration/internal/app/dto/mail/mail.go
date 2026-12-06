package mail

import (
	"time"

	"grovehub/libs/core/request"
)

type SearchRequest struct {
	TenantID string `json:"tenantId"`
	After    string `json:"after,omitempty"`
	Limit    int    `json:"limit"`
}

// Receipt is Integration-owned provider delivery state. ACCEPTED is provider
// acceptance, not inbox delivery.
type Receipt struct {
	DeliveryID string     `json:"deliveryId"`
	State      string     `json:"state"`
	ReservedAt *time.Time `json:"reservedAt,omitempty"`
	AcceptedAt *time.Time `json:"acceptedAt,omitempty"`
}

type Report struct {
	TenantID   string    `json:"tenantId"`
	Receipts   []Receipt `json:"receipts"`
	NextCursor string    `json:"nextCursor,omitempty"`
}

// SearchHTTPRequest binds the existing diagnostic body to the generated HTTP transport.
type SearchHTTPRequest struct {
	request.Request
	RequestBody SearchRequest
}
