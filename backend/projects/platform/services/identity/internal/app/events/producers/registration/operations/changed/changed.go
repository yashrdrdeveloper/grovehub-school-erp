package changed

import (
	"context"

	"grovehub/services/identity/internal/app/events/producers/registration"
)

type Operation interface {
	Enqueue(context.Context, registration.Registration) error
}
