package constants

import lifecycle "grovehub/services/identity/internal/app/constants/domain"

const InvitationQueued = "QUEUED"

const (
	ErrorMetadataFieldKey = "field"
	InvalidUsernameField  = "username"
	ConflictResourceKey   = "resource"
	AccountResource       = "account"
)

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
	AccountSuspendAction    = lifecycle.Suspend
	AccountActivateAction   = lifecycle.Activate
	AccountDeactivateAction = lifecycle.Deactivate
)
