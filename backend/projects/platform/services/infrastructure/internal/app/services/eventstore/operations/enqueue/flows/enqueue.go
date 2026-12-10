package flows

import (
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	"grovehub/services/infrastructure/internal/app/entity"
)

type Enqueue struct {
	Event dto.Event
	Entry entity.Messaging
}
