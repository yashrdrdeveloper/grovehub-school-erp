package constants

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

type Rule struct {
	Permission          authconstants.PermissionCode
	SelfService         bool
	BlockedUntilCutover bool
	ScopedRead          bool
	ScopedMutation      bool
}
