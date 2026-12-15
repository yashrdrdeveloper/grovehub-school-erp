package watch

import (
	"context"
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type WatchOperation interface {
	Watch(context.Context, string, string) (connectiondto.Watch, error)
	ProcessPush(context.Context, mailcapability.PushNotification) error
	RenewExpiring(context.Context) error
}
