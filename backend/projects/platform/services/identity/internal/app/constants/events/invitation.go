package events

const (
	PurposeAccountSetup     = "ACCOUNT_SETUP"
	PurposePasswordReset    = "PASSWORD_RESET"
	PurposeUnknown          = "UNKNOWN"
	Queued                  = "QUEUED"
	Claimed                 = "CLAIMED"
	Delivered               = "DELIVERED"
	Suppressed              = "SUPPRESSED"
	RetryScheduled          = "RETRY_SCHEDULED"
	ReasonInvalidProof      = "INVALID_PROOF"
	ReasonAccountIneligible = "ACCOUNT_INELIGIBLE"
	ReasonDeliveryUncertain = "DELIVERY_UNCERTAIN"
	ReasonDeliveryFailed    = "DELIVERY_FAILED"
)
