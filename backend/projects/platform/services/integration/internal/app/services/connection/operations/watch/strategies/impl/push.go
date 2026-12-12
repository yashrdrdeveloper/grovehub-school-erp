package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	providerconstants "grovehub/services/integration/internal/app/constants/provider"
	mailboxevents "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/watch/flows"
)

// @ChainOfResponsibility
func (s *watchStrategy) ProcessPush(ctx context.Context, notification gmail.PushNotification) error {
	state := flows.Push{Notification: notification}
	_, _, err := corepipeline.RunService(ctx, &state, s.authorizePush, s.loadMailbox, s.publishPush)
	return err
}

func (s *watchStrategy) authorizePush(ctx context.Context, _ *flows.Push) corepipeline.Outcome[struct{}] {
	if err := connectionhelpers.RequireVerifiedPush(ctx); err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	if !s.pushConfigured() {
		return corepipeline.Fail[struct{}](connectionhelpers.ErrPushUnavailable)
	}
	if utils.IsNull(s.watchRepository) || utils.IsNull(s.events) {
		return corepipeline.Fail[struct{}](connectionhelpers.ErrPushUnavailable)
	}
	return corepipeline.Next[struct{}]()
}

func (s *watchStrategy) loadMailbox(ctx context.Context, state *flows.Push) corepipeline.Outcome[struct{}] {
	matches, err := s.watchRepository.GetGmailByMailbox(ctx, state.Notification.EmailAddress)
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Connections = matches
	return corepipeline.Next[struct{}]()
}

func (s *watchStrategy) publishPush(ctx context.Context, state *flows.Push) corepipeline.Outcome[struct{}] {
	// Integration publishes provider hints, not mailbox messages or consumer cursors.
	// Resolve each tenant independently, including tenants sharing a provider mailbox.
	var failures error
	for _, connection := range state.Connections {
		publishCtx, active, err := connectionhelpers.MailboxExecution(ctx, connection.TenantID)
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		if !active {
			continue
		}
		if s.events == nil {
			return corepipeline.Fail[struct{}](errors.New(errorconstants.IntegrationMessagingIsUnavailableMessage))
		}
		payload := mailboxevents.Payload{
			Provider:     providerconstants.Gmail,
			ConnectionID: connection.ID,
			TenantID:     connection.TenantID,
			OwnerGID:     connection.OwnerGID,
			Mailbox:      state.Notification.EmailAddress,
			HistoryHint:  state.Notification.HistoryID,
		}
		if err := s.events.PublishChanged(publishCtx, payload); err != nil {
			failures = errors.Join(failures, err)
		}
	}
	if failures != nil {
		return corepipeline.Fail[struct{}](failures)
	}
	return corepipeline.Return(struct{}{}, false)
}
