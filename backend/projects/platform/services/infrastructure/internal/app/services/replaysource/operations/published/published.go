package published

import (
	"context"
	client "grovehub/services/infrastructure/client/messaging"
)

type Operation interface {
	Published(context.Context, string, string, string) (client.Event, error)
}
