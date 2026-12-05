package impl

import (
	"grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/integration/client/connection"
)

type accessor struct{ connection.Client }

var _ integration.Accessor = (*accessor)(nil)

func New(client connection.Client) integration.Accessor { return &accessor{Client: client} }
