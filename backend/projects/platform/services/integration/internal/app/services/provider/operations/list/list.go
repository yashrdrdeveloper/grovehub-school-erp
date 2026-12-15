package list

import (
	"context"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
)

type ListOperation interface {
	Providers(context.Context) []providerdto.Descriptor
}
