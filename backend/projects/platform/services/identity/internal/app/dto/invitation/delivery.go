package invitation

import "time"

// DeliveryEvent contains only invitation delivery lifecycle metadata.
// Mail content, addresses, tokens and request hashes are deliberately absent.
type DeliveryEvent struct {
	TenantID      string     `json:"tenantId"`
	AccountID     string     `json:"accountId"`
	Purpose       string     `json:"purpose"`
	Operation     string     `json:"operation"`
	Attempt       int        `json:"attempt"`
	Reason        string     `json:"reason,omitempty"`
	NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
}
