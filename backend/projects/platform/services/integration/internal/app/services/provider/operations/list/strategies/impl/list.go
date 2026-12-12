package impl

import (
	"context"
	"grovehub/libs/core/utils"

	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	"grovehub/services/integration/internal/app/services/provider/operations/list/strategies"
)

// @Strategy
type listStrategy struct {
	registry providercontracts.Registry
}

var _ strategies.Strategy = (*listStrategy)(nil)

func New(registry providercontracts.Registry) strategies.Strategy {
	return &listStrategy{registry: registry}
}

func (s *listStrategy) Execute(_ context.Context) []providerdto.Descriptor {
	if utils.IsNull(s) || utils.IsNull(s.registry) {
		return nil
	}
	return s.registry.List()
}
