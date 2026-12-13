package impl

import (
	"context"
	"encoding/json"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	eventconstants "grovehub/services/integration/internal/app/constants/authorization"

	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	helpers "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox/helpers"
	strategies "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox/strategies"
)

type ChangedStrategy struct{}

var _ strategies.ChangedStrategy = (*ChangedStrategy)(nil)

func New() strategies.ChangedStrategy { return &ChangedStrategy{} }

func (strategy *ChangedStrategy) Build(ctx context.Context, payload connectiondto.MailboxChanged) (string, []byte, map[string]string, error) {
	if ctx == nil || ctx.Err() != nil {
		return "", nil, nil, scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Tenant ||
		execution.Target.TenantID != payload.TenantID || utils.ValidateUUID(execution.Target.ProjectID) != nil ||
		execution.Capability != eventconstants.MailboxPublishCapability ||
		execution.PrincipalType != scope.System || execution.PrincipalID != eventconstants.GmailPushPrincipal {
		return "", nil, nil, scope.ErrDenied
	}
	event := helpers.BuildChanged(ctx, payload)
	event.ProjectID = execution.Target.ProjectID
	encoded, err := json.Marshal(event)
	if err != nil {
		return "", nil, nil, err
	}
	return connectiondto.MailboxChangedTopic, encoded, helpers.ChangedMetadata(event), nil
}
