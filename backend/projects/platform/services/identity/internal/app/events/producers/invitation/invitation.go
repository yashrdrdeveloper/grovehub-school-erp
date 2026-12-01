// Package invitation defines Identity-owned delivery event contracts.
package invitation

import (
	"time"

	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

const EventType = eventconstants.InvitationDeliveryChanged

// Delivery contains only delivery lifecycle metadata, never mail content.
type Delivery struct {
	TenantID      string     `json:"tenantId"`
	AccountID     string     `json:"accountId"`
	Purpose       string     `json:"purpose"`
	Operation     string     `json:"operation"`
	Attempt       int        `json:"attempt"`
	Reason        string     `json:"reason,omitempty"`
	NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
}
