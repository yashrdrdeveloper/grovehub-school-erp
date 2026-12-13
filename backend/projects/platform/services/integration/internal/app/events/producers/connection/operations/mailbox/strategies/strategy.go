package strategies

import (
	"context"

	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

// @Strategy
type ChangedStrategy interface {
	Build(ctx context.Context, payload connectiondto.MailboxChanged) (string, []byte, map[string]string, error)
}
