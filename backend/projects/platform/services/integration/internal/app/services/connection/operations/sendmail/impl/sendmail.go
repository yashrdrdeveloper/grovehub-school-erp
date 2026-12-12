package impl

import (
	"context"
	"encoding/json"
	"errors"
	"grovehub/libs/core/utils"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	dto "grovehub/services/integration/internal/app/dto/connection"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	sendmailcontract "grovehub/services/integration/internal/app/services/connection/operations/sendmail"
)

type ActionExecutor interface {
	ExecuteSystemMail(context.Context, string, json.RawMessage) (any, error)
}

type SendMailOperation struct{ executor ActionExecutor }

func New(executor ActionExecutor) sendmailcontract.SendMailOperation {
	return &SendMailOperation{executor: executor}
}

func (operation *SendMailOperation) SendSystemMail(ctx context.Context, tenant string, input dto.SystemMailRequest) (dto.SystemMailReceipt, error) {
	if len(input.Recipients) == 0 || input.Subject == "" || (input.HTMLBody == "" && input.TextBody == "") {
		return dto.SystemMailReceipt{}, errors.New(errorconstants.InvalidSystemMailRequestMessage)
	}
	body := struct {
		HTML string `json:"html,omitempty"`
		Text string `json:"text,omitempty"`
	}{HTML: input.HTMLBody, Text: input.TextBody}
	payload, err := json.Marshal(struct {
		DeliveryID string   `json:"deliveryId,omitempty"`
		To         []string `json:"to"`
		Subject    string   `json:"subject"`
		Body       any      `json:"body"`
	}{DeliveryID: input.DeliveryID, To: input.Recipients, Subject: input.Subject, Body: body})
	if err != nil {
		return dto.SystemMailReceipt{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.executor) {
		return dto.SystemMailReceipt{}, providerhelpers.ErrProviderUnavailable
	}
	if _, err := operation.executor.ExecuteSystemMail(ctx, tenant, payload); err != nil {
		return dto.SystemMailReceipt{}, err
	}
	return dto.SystemMailReceipt{Accepted: true}, nil
}
