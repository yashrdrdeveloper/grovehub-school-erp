package messaging

import (
	consume "grovehub/services/infrastructure/internal/app/services/messaging/operations/consume"
	health "grovehub/services/infrastructure/internal/app/services/messaging/operations/health"
	publish "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish"
)

type Service interface {
	publish.PublishOperation
	consume.ConsumeOperation
	health.HealthOperation
	Close() error
}
