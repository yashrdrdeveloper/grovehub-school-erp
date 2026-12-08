package strategies

import (
	"context"
	inframessaging "grovehub/services/infrastructure/client/messaging"
)

// @Strategy
type Strategy interface {
	Execute(ctx context.Context, topic string, handler inframessaging.Handler) error
}
