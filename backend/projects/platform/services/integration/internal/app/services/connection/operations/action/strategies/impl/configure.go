package impl

import (
	"context"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
	"grovehub/services/integration/internal/app/entity"
	"time"

	corepipeline "grovehub/libs/core/pipeline"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	mailconstants "grovehub/services/integration/internal/app/providers/mailprovider/constants"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/action/flows"
)

// @ChainOfResponsibility
func (s *actionStrategy) ConfigureSystemMailSender(ctx context.Context, tenantID string, connectionID string) error {
	state := flows.ConfigureSender{TenantID: tenantID, ConnectionID: connectionID}
	_, _, err := corepipeline.RunService(ctx, &state, s.loadSender, s.validateSender, s.persistSender)
	return err
}

func (s *actionStrategy) loadSender(ctx context.Context, state *flows.ConfigureSender) corepipeline.Outcome[struct{}] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	if utils.IsNull(s) || utils.IsNull(s.repository) {
		return corepipeline.Fail[struct{}](providerhelpers.ErrProviderUnavailable)
	}
	sender, err := s.repository.Get(ctx, state.TenantID, state.ConnectionID)
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	if sender.Status != domainconstants.Active {
		return corepipeline.Fail[struct{}](connectionhelpers.ErrConnectionInactive)
	}
	state.Sender = sender
	return corepipeline.Next[struct{}]()
}

func (s *actionStrategy) validateSender(_ context.Context, state *flows.ConfigureSender) corepipeline.Outcome[struct{}] {
	if s.actions == nil {
		return corepipeline.Fail[struct{}](providerhelpers.ErrProviderUnavailable)
	}
	for _, action := range s.actions.Actions(state.Sender.Provider) {
		if action == mailconstants.MailSend {
			return corepipeline.Next[struct{}]()
		}
	}
	return corepipeline.Fail[struct{}](providerhelpers.ErrProviderUnavailable)
}

func (s *actionStrategy) persistSender(ctx context.Context, state *flows.ConfigureSender) corepipeline.Outcome[struct{}] {
	if utils.IsNull(s.unit) || utils.IsNull(s.senders) || utils.IsNull(s.events) {
		return corepipeline.Fail[struct{}](providerhelpers.ErrProviderUnavailable)
	}
	now := time.Now().UTC()
	err := s.unit.Run(ctx, func(tx context.Context) error {
		if err := s.senders.Set(tx, entity.SystemMailSender{TenantID: state.TenantID, ConnectionID: state.ConnectionID, UpdatedAt: now}); err != nil {
			return err
		}
		return s.events.RecordActivity(tx, state.Sender, eventconstants.ActivitySystemMailSenderSetup, now)
	})
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	return corepipeline.Return(struct{}{}, false)
}
