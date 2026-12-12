package create

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type CreateOperation interface {
	Create(context.Context, string, connectiondto.CreateConnection) (connectiondto.Connection, error)
}
