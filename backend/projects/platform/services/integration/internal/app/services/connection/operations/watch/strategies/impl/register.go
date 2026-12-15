package impl

import (
	"context"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	providerconstants "grovehub/services/integration/internal/app/constants/provider"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/watch/flows"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @ChainOfResponsibility
func (s *watchStrategy) Watch(ctx context.Context, tenantID, id string) (connectiondto.Watch, error) {
	state := flows.Watch{TenantID: tenantID, ID: id}
	result, _, err := corepipeline.RunService(ctx, &state, s.loadWatch, s.registerWatch, s.persistWatch)
	return result, err
}

func (s *watchStrategy) loadWatch(ctx context.Context, state *flows.Watch) corepipeline.Outcome[connectiondto.Watch] {
	if !s.pushConfigured() {
		return corepipeline.Fail[connectiondto.Watch](connectionhelpers.ErrPushUnavailable)
	}
	if utils.IsNull(s.repository) {
		return corepipeline.Fail[connectiondto.Watch](connectionhelpers.ErrPushUnavailable)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, state.ID)
	if err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, connection.OwnerGID); err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	if connection.Provider != providerconstants.Gmail || connection.Status != domainconstants.Active {
		return corepipeline.Fail[connectiondto.Watch](connectionhelpers.ErrConnectionInactive)
	}
	if utils.IsNull(s.watchRepository) || utils.IsNull(s.tokens) || utils.IsNull(s.validator) {
		return corepipeline.Fail[connectiondto.Watch](connectionhelpers.ErrPushUnavailable)
	}
	generation, err := connectionhelpers.RequireTenantGeneration(ctx, connection.TenantID)
	if err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	if _, err := coreannotation.Process(connectionvalidator.PairInput{TenantID: state.TenantID, ResourceID: state.ID}, s.validator.WatchRules()); err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	state.Connection = connection
	state.Generation = generation
	return corepipeline.Next[connectiondto.Watch]()
}

func (s *watchStrategy) registerWatch(ctx context.Context, state *flows.Watch) corepipeline.Outcome[connectiondto.Watch] {
	token, err := s.tokens.ValidProviderToken(ctx, state.ID, providerconstants.Gmail)
	if err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	historyID, expiration, err := s.watcher.Watch(ctx, token.AccessToken, s.pushTopic)
	if err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	state.HistoryID = historyID
	state.Expiration = expiration
	return corepipeline.Next[connectiondto.Watch]()
}

func (s *watchStrategy) persistWatch(ctx context.Context, state *flows.Watch) corepipeline.Outcome[connectiondto.Watch] {
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	if err := s.watchRepository.SaveWatch(ctx, state.ID, state.HistoryID, state.Expiration); err != nil {
		return corepipeline.Fail[connectiondto.Watch](err)
	}
	return corepipeline.Return(connectiondto.Watch{ConnectionID: state.ID, ExpiresAt: state.Expiration}, false)
}
