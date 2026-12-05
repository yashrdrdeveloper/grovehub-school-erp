package transition

import (
	"context"

	accountdto "grovehub/services/identity/internal/app/dto/account"
)

type Request struct {
	AccountID string
	Action    string
	Version   int64
}

// Operation executes a reviewed, versioned account lifecycle change.
type Operation interface {
	Execute(ctx context.Context, request Request) (accountdto.Account, error)
}
