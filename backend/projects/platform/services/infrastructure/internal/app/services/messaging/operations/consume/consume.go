package consume

import (
	"context"
	inframessaging "grovehub/services/infrastructure/client/messaging"
)

type ConsumeOperation interface {
	Consume(context.Context, string, inframessaging.Handler) error
}
