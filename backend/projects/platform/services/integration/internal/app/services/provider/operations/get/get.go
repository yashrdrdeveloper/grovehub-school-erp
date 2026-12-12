package get

import (
	"context"
	dto "grovehub/services/integration/internal/app/dto/provider"
)

type GetOperation interface {
	Provider(context.Context, string) (dto.ProviderDetails, error)
}
