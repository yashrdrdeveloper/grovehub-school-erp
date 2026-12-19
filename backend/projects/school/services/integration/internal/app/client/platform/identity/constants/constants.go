package constants

const (
	AccountCreatePath        = "/identity/restricted/accounts"
	AccountGetPath           = "/identity/restricted/accounts/%s"
	AccountSearchPath        = "/identity/restricted/accounts/search"
	CapabilityRegister       = "/identity/restricted/capabilities/register"
	CapabilityActivate       = "/identity/restricted/capabilities/activate"
	CapabilityEntitlement    = "/identity/restricted/capabilities/entitlements"
	CapabilityProvision      = "/identity/restricted/capabilities/provision"
	SessionResolvePath       = "/identity/restricted/auth/session/resolve"
	SessionResolveCapability = "identity.auth.session.resolve"
	IdentityProofHeader      = "X-GH-Identity-Proof"
	LoginPath                = "/identity/restricted/auth/login"
)
