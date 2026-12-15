package strategies

import (
	"context"
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

// @Strategy
type Strategy interface {
	Watch(ctx context.Context, tenantID, id string) (connectiondto.Watch, error)
	ProcessPush(ctx context.Context, notification mailcapability.PushNotification) error
	RenewExpiring(ctx context.Context) error
}
