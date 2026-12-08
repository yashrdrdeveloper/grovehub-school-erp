package authentication

type TokenPurpose string

const (
	AccountSetup  TokenPurpose = "ACCOUNT_SETUP"
	PasswordReset TokenPurpose = "PASSWORD_RESET"
	SetupGrant    TokenPurpose = "SETUP_GRANT"
	ResetGrant    TokenPurpose = "RESET_GRANT"
)
