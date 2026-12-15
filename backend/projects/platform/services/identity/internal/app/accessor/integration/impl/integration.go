package impl

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/integration/client/connection"
)

type integrationAccessor struct {
	connectionClient connection.Client
}

var _ integration.Accessor = (*integrationAccessor)(nil)

func New(client connection.Client) integration.Accessor {
	if utils.IsNull(client) {
		return nil
	}
	return &integrationAccessor{connectionClient: client}
}
