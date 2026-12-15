package strategies

import (
	"context"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
)

// @Strategy
type Strategy interface {
	Execute(ctx context.Context) []providerdto.Descriptor
}
