package activity

import (
	"context"

	"grovehub/services/infrastructure/client/messaging"
)

// Consumer is the Audit delivery processing contract.
type Consumer interface {
	Process(context.Context, string, messaging.Message) (string, error)
}
