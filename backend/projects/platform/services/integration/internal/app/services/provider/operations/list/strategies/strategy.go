package strategies

import (
	"context"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
)

// @Strategy
type Strategy interface {
	Execute(ctx context.Context) []providerdto.Descriptor
}
