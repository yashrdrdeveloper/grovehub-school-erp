package routepolicy

// Account route policy keys are shared by protected service admission and the policy inventory.
const (
	AccountCreate     = "POST /identity/protected/accounts"
	AccountSearch     = "POST /identity/protected/accounts/search"
	AccountRoles      = "GET /identity/protected/accounts/roles"
	AccountGet        = "GET /identity/protected/accounts/{accountId}"
	AccountPerson     = "GET /identity/protected/accounts/{accountId}/person"
	AccountUpdate     = "PATCH /identity/protected/accounts/{accountId}"
	AccountSuspend    = "PATCH /identity/protected/accounts/{accountId}/suspend"
	AccountActivate   = "PATCH /identity/protected/accounts/{accountId}/activate"
	AccountDeactivate = "PATCH /identity/protected/accounts/{accountId}/deactivate"
	AccountResend     = "POST /identity/protected/accounts/{accountId}/resend-invitation"
)
