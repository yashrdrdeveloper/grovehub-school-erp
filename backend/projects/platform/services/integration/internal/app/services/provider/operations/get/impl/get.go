package impl

import (
	"context"
	"grovehub/libs/core/utils"
	dto "grovehub/services/integration/internal/app/dto/provider"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	get "grovehub/services/integration/internal/app/services/provider/operations/get"
	"grovehub/services/integration/internal/app/services/provider/operations/get/strategies"
)

type GetOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) get.GetOperation { return &GetOperation{strategy: strategy} }

func (service *GetOperation) Provider(ctx context.Context, id string) (dto.ProviderDetails, error) {
	if utils.IsNull(service) || utils.IsNull(service.strategy) {
		return dto.ProviderDetails{}, providerhelpers.ErrProviderUnavailable
	}
	return service.strategy.Execute(ctx, id)
}
