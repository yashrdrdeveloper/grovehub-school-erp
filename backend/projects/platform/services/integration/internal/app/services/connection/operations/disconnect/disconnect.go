package disconnect

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type DisconnectOperation interface {
	Disconnect(context.Context, string, string) (connectiondto.Connection, error)
}
