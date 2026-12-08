package messaging

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

// Validator validates durable event commands independently of persistence.
type Validator interface {
	EventRules() coreannotation.ValidationRules[dto.Event]
}
