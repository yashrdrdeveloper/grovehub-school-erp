package activity

import (
	"context"

	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
)

// Consumer is the Audit delivery processing contract.
type Consumer interface {
	Process(context.Context, string, messaging.Message) (string, error)
}
