package changed

import (
	"context"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
)

type Operation interface {
	Record(context.Context, *approvaldto.ResourceSnapshot, approvaldto.ResourceSnapshot) error
}
