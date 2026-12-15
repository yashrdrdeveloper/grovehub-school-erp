package flows

import (
	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	"grovehub/services/integration/internal/app/entity"
)

type Credential struct {
	ConnectionID string
	Provider     string
	Connection   entity.Connection
	Generation   int64
	Token        maildto.OAuthToken
}
