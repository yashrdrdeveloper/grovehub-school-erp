package get

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type GetOperation interface {
	Get(context.Context, string, string) (connectiondto.Connection, error)
}
