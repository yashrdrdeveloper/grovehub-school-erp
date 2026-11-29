package flows

import (
	"grovehub/services/integration/internal/app/entity"
)

type Finish struct {
	Provider   string
	Code       string
	State      string
	OAuthState entity.OAuthState
	Connection entity.Connection
	Mailbox    string
	Encrypted  []byte
}
