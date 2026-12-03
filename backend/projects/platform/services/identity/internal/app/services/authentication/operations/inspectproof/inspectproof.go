package inspectproof

import (
	"context"

	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

// Operation inspects a proof without consuming it.
type Operation interface {
	Execute(ctx context.Context, proof string, purpose string) (authdto.GrantResult, error)
}
