package authentication

import "time"

const (
	AccessSecretBytes  = 32
	RefreshSecretBytes = 48
	ProofSecretBytes   = 32
	UserAgentMaxBytes  = 255
	MaxProofAttempts   = 2
	MaxSecretBytes     = 128

	AccessLifetime             = 15 * time.Minute
	RefreshLifetime            = 30 * 24 * time.Hour
	GrantLifetime              = 10 * time.Minute
	RecentAuthenticationWindow = 5 * time.Minute
	RejectedAuditTimeout       = 2 * time.Second

	AccessMaxAge  = int(AccessLifetime / time.Second)
	RefreshMaxAge = int(RefreshLifetime / time.Second)
	GrantMaxAge   = int(GrantLifetime / time.Second)

	RecoveryPurpose   = "recovery"
	InvitationPurpose = "invitation"
	ResetGrantPurpose = "reset-grant"
)
