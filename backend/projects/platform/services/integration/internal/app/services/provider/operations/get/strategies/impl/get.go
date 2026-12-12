package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	dto "grovehub/services/integration/internal/app/dto/provider"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	"grovehub/services/integration/internal/app/services/provider/operations/get/flows"
	"grovehub/services/integration/internal/app/services/provider/operations/get/strategies"
)

// @Strategy
type getStrategy struct {
	registry providercontracts.Registry
	actions  providercontracts.ActionRegistry
	oauth    mailcontracts.OAuthRegistry
}

var _ strategies.Strategy = (*getStrategy)(nil)

func New(registry providercontracts.Registry, actions providercontracts.ActionRegistry, oauth mailcontracts.OAuthRegistry) strategies.Strategy {
	return &getStrategy{registry: registry, actions: actions, oauth: oauth}
}

// @ChainOfResponsibility
func (s *getStrategy) Execute(ctx context.Context, id string) (dto.ProviderDetails, error) {
	state := flows.Get{ID: id}
	result, _, err := corepipeline.RunService(ctx, &state, s.loadProvider, s.describeProvider)
	return result, err
}

func (s *getStrategy) loadProvider(_ context.Context, state *flows.Get) corepipeline.Outcome[dto.ProviderDetails] {
	if utils.IsNull(s) || utils.IsNull(s.registry) {
		return corepipeline.Fail[dto.ProviderDetails](providerhelpers.ErrProviderUnavailable)
	}
	provider, err := s.registry.Find(state.ID)
	if err != nil {
		return corepipeline.Fail[dto.ProviderDetails](err)
	}
	state.Descriptor = provider.Descriptor()
	return corepipeline.Next[dto.ProviderDetails]()
}

func (s *getStrategy) describeProvider(_ context.Context, state *flows.Get) corepipeline.Outcome[dto.ProviderDetails] {
	if utils.IsNull(s) || utils.IsNull(s.actions) || utils.IsNull(s.oauth) {
		return corepipeline.Fail[dto.ProviderDetails](providerhelpers.ErrProviderUnavailable)
	}
	_, err := s.oauth.Find(state.Descriptor.ID)
	return corepipeline.Return(dto.ProviderDetails{
		Provider:         state.Descriptor,
		AvailableActions: s.actions.Actions(state.Descriptor.ID),
		OAuthConfigured:  err == nil,
	}, false)
}
