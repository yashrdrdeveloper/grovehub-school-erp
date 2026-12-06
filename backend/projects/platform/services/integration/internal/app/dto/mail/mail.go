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

// Row contains only operator diagnostic fields. ACCEPTED is provider
// acceptance, not inbox delivery.
type Row struct {
	DeliveryID        string     `json:"deliveryId"`
	AccountID         *string    `json:"accountId,omitempty"`
	Purpose           *string    `json:"purpose,omitempty"`
	IdentityState     string     `json:"identityState"`
	IntegrationState  string     `json:"integrationState"`
	SuppressionReason *string    `json:"suppressionReason,omitempty"`
	ReservedAt        *time.Time `json:"reservedAt,omitempty"`
	AcceptedAt        *time.Time `json:"acceptedAt,omitempty"`
	Disposition       string     `json:"disposition"`
}

type Report struct {
	TenantID   string `json:"tenantId"`
	Rows       []Row  `json:"rows"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// SearchHTTPRequest binds the existing diagnostic body to the generated HTTP transport.
type SearchHTTPRequest struct {
	request.Request
	RequestBody SearchRequest
}
