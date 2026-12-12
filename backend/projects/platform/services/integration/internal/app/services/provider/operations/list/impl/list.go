package impl

import (
	"context"
	"grovehub/libs/core/utils"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	list "grovehub/services/integration/internal/app/services/provider/operations/list"
	"grovehub/services/integration/internal/app/services/provider/operations/list/strategies"
)

type ListOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) list.ListOperation { return &ListOperation{strategy: strategy} }

func (service *ListOperation) Providers(ctx context.Context) []providerdto.Descriptor {
	if utils.IsNull(service) || utils.IsNull(service.strategy) {
		return nil
	}
	return service.strategy.Execute(ctx)
}
