package process

import (
	"context"

	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
)

type Operation interface {
	Process(context.Context, string, messaging.Message) (string, error)
}
