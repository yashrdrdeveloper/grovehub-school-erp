package mail

import "time"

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
