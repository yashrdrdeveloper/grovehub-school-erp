package watch

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
)

type WatchOperation interface {
	Watch(context.Context, string, string) (connectiondto.Watch, error)
	ProcessPush(context.Context, gmail.PushNotification) error
	RenewExpiring(context.Context) error
}
