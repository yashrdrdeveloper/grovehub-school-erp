package flows

import (
	foundation "grovehub/services/identity/internal/app/accessor/foundation"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// Register is scoped to one registration request and is never stored globally.
type Register struct {
	Request accountdto.Create
	Person  foundation.Person
	Actor   principal.Principal
	Key     string
	Digest  string
}
