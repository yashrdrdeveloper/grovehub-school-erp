package impl

import (
	"context"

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
	return s.registry.List()
}
