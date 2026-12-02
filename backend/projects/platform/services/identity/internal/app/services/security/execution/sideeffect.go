package execution

import "grovehub/services/identity/internal/app/services/security/execution/constants"

func authenticationSideEffect(source, effect string) bool {
	switch source {
	case constants.Login:
		return effect == constants.AuthenticationAudit || effect == constants.RejectedLogin
	case constants.Reset:
		return effect == constants.AuthenticationAudit
	case constants.Setup:
		return effect == constants.AccountSetup
	default:
		return false
	}
}
