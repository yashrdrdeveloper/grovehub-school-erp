package rolemetadata

import (
	"context"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
)

type Recorder interface {
	Record(ctx context.Context, before *approvaldto.ResourceSnapshot, after approvaldto.ResourceSnapshot) error
}
