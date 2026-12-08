package messaging

import (
	"context"

	inframessaging "grovehub/services/infrastructure/client/messaging"
)

type Service interface {
	Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error
	PublishWithOptions(ctx context.Context, topic string, payload []byte, metadata map[string]string, options inframessaging.PublishOptions) error
	Consume(ctx context.Context, topic string, handler inframessaging.Handler) error
	Health(ctx context.Context) error
	Close() error
}
