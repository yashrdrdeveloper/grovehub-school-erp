package flows

import (
	"grovehub/services/integration/internal/app/entity"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
)

type Credential struct {
	ConnectionID string
	Provider     string
	Connection   entity.Connection
	Generation   int64
	Token        maildto.OAuthToken
}
