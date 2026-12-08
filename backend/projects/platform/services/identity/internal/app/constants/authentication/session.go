package authentication

import "time"

const (
	IdentityProofHeader       = "X-GH-Identity-Proof"
	ProjectIDHeader           = "X-GH-Project-ID"
	CookieHeader              = "Cookie"
	AuthorizationHeader       = "Authorization"
	MaximumIdentityProofBytes = 2048
	ProofTargetCookie         = "COOKIE"
	ProofTargetBearer         = "BEARER"
	ProofKindRefresh          = "Refresh"
	ProofKindReset            = "Reset"
	ProofKindSetup            = "Setup"
	ProofKindRecovery         = "Recovery"
	ProofKindInvitation       = "Invitation"
	ProofTokenSeparator       = ":"
	BearerSeparator           = " "
	InvalidProofTargetMessage = "identity proof target is not configured"
	RejectedProofScopeMessage = "identity proof scope rejected"
	RejectedProofMessage      = "identity proof rejected"
	InvalidProofValueMessage  = "identity proof target is invalid"
	InvalidProofCookieMessage = "identity proof cookie is invalid"
	InvalidProofSchemeMessage = "identity proof scheme is invalid"

	AccessSecretBytes  = 32
	RefreshSecretBytes = 48
	ProofSecretBytes   = 32
	UserAgentMaxBytes  = 255
	MaxProofAttempts   = 2
	MaxSecretBytes     = 128

	AccessLifetime                               = 15 * time.Minute
	RefreshLifetime                              = 30 * 24 * time.Hour
	GrantLifetime                                = 10 * time.Minute
	RecentAuthenticationWindow                   = 5 * time.Minute
	RejectedAuditTimeout                         = 2 * time.Second
	RejectedAuditOperationLogKey                 = "operation"
	AuthenticationFailureAuditUnavailableMessage = "authentication failure audit unavailable"

	AccessMaxAge  = int(AccessLifetime / time.Second)
	RefreshMaxAge = int(RefreshLifetime / time.Second)
	GrantMaxAge   = int(GrantLifetime / time.Second)

	RecoveryPurpose   = "recovery"
	InvitationPurpose = "invitation"
	ResetGrantPurpose = "reset-grant"
)
