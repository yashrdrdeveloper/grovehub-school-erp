package nats

import (
	"context"
	inframessaging "grovehub/services/infrastructure/client/messaging"
)

// @ExternalService
type Service interface {
	Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error
	Consume(ctx context.Context, topic string, handler inframessaging.Handler) error
	Health(ctx context.Context) error
	Close() error
}
