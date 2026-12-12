package impl

import (
	"context"
	"encoding/json"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	sendermailrepo "grovehub/services/integration/internal/app/repository/systemmailsender"

	"github.com/google/uuid"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	mailconstants "grovehub/services/integration/internal/app/providers/mailprovider/constants"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/action/flows"
)

// @ChainOfResponsibility
func (s *actionStrategy) ExecuteSystemMail(ctx context.Context, tenantID string, input json.RawMessage) (any, error) {
	state := flows.SystemMail{TenantID: tenantID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &state, s.prepareMail, s.replayMail, s.sendMail)
	return result, err
}

func (s *actionStrategy) prepareMail(ctx context.Context, state *flows.SystemMail) corepipeline.Outcome[any] {
	if _, err := connectionhelpers.RequireTenantGeneration(ctx, state.TenantID); err != nil {
		return corepipeline.Fail[any](err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(state.Input, &fields); err != nil {
		return corepipeline.Fail[any](err)
	}
	raw, ok := fields["deliveryId"]
	if !ok {
		return corepipeline.Next[any]()
	}
	if err := json.Unmarshal(raw, &state.DeliveryID); err != nil {
		return corepipeline.Fail[any](errors.New(errorconstants.InvalidMailDeliveryIdentifierMessage))
	}
	parsed, err := uuid.Parse(state.DeliveryID)
	if err != nil || parsed == uuid.Nil || parsed.String() != state.DeliveryID || s.delivery == nil {
		return corepipeline.Fail[any](errors.New(errorconstants.MailDeliveryDeduplicationUnavailableOrInvalidIdentifierMessage))
	}
	delete(fields, "deliveryId")
	state.Input, err = json.Marshal(fields)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	return corepipeline.Next[any]()
}

func (s *actionStrategy) replayMail(ctx context.Context, state *flows.SystemMail) corepipeline.Outcome[any] {
	if state.DeliveryID == "" {
		return corepipeline.Next[any]()
	}
	found, err := s.delivery.Replay(ctx, state.TenantID, state.DeliveryID, state.Input)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	if found {
		return corepipeline.Return[any](nil, false)
	}
	return corepipeline.Next[any]()
}

func (s *actionStrategy) sendMail(ctx context.Context, state *flows.SystemMail) corepipeline.Outcome[any] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[any](err)
	}
	if utils.IsNull(s) || utils.IsNull(s.senders) || utils.IsNull(s.repository) {
		return corepipeline.Fail[any](providerhelpers.ErrProviderUnavailable)
	}
	sender, err := s.senders.Get(ctx, state.TenantID)
	if errors.Is(err, sendermailrepo.ErrNotFound) {
		return corepipeline.Fail[any](connectionrepo.ErrConnectionNotFound)
	}
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, sender.ConnectionID)
	if err != nil || connection.Status != domainconstants.Active {
		return corepipeline.Fail[any](connectionrepo.ErrConnectionNotFound)
	}
	result, err := s.executeAction(ctx, state.TenantID, connection.ID, mailconstants.MailSend, state.Input, state.DeliveryID)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	return corepipeline.Return[any](result, false)
}
