package flows

import (
	foundation "grovehub/services/foundation/client/person"
	accountdto "grovehub/services/identity/internal/app/dto/account"
)

// Register is scoped to one registration request and is never stored globally.
type Register struct {
	Request accountdto.Create
	Person  foundation.Person
}
