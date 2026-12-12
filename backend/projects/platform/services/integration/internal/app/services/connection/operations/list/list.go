package list

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type ListOperation interface {
	List(context.Context, string, string) ([]connectiondto.Connection, error)
}
