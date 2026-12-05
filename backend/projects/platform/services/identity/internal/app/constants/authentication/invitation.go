package authentication

import "time"

const (
	EncryptionKeyBytes = 32
	SetupMinutes       = 30
	ResetMinutes       = 15
	RetryExponentLimit = 9

	SendTimeout    = 10 * time.Second
	ResendCooldown = 30 * time.Second

	ProofFragment     = "proof"
	AccountIneligible = "ACCOUNT_INELIGIBLE"
	InvalidProof      = "INVALID_PROOF"
	DeliveryUncertain = "DELIVERY_UNCERTAIN"
)
