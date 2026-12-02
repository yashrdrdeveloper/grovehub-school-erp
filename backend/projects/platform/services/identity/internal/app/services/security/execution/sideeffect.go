package execution

func authenticationSideEffect(source, effect string) bool {
	switch source {
	case "identity.auth.login":
		return effect == "identity.authentication.audit" || effect == "identity.authentication.rejected-login"
	case "identity.auth.reset":
		return effect == "identity.authentication.audit"
	case "identity.auth.setup":
		return effect == "identity.account.setup"
	default:
		return false
	}
}
