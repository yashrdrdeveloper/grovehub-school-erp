package constants

const InvitationQueued = "QUEUED"

const (
	PasswordReset         = "PASSWORD_RESET"
	PasswordChanged       = "PASSWORD_CHANGED"
	LoggedOut             = "LOGGED_OUT"
	AllSessionsRevoked    = "ALL_SESSIONS_REVOKED"
	SessionRevoked        = "REVOKED"
	Reauthenticated       = "REAUTHENTICATED"
	RecoveryDeliveryEmail = "EMAIL"
)

const (
	RecoveryProofPrefix   = "Recovery"
	InvitationProofPrefix = "Invitation"
	CSRFSecretBytes       = 32
	SessionIDPathParam    = "sessionId"
)

const (
	AccountSuspendAction    = "suspend"
	AccountActivateAction   = "activate"
	AccountDeactivateAction = "deactivate"
)
