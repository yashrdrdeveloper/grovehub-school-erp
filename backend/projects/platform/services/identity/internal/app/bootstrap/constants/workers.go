package constants

import "time"

const (
	InvitationPollInterval    = 10 * time.Second
	InvitationRunTimeout      = 20 * time.Second
	InvitationDeliveryWarning = "Identity invitation delivery failed; retry scheduled"
)
