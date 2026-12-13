package activity

import (
	"context"

	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
)

type Consumer interface {
	Process(context.Context, string, messaging.Message) (string, error)
}
