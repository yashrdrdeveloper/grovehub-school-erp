package setupstatus

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/account"
)

type Operation interface {
	Execute(ctx context.Context, grant string) (dto.SetupStatusResult, error)
}
