package list

import (
	"context"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
)

type ListOperation interface {
	Providers(context.Context) []providerdto.Descriptor
}
