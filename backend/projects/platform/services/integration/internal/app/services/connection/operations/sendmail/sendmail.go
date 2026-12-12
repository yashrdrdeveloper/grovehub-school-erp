package sendmail

import (
	"context"
	"encoding/json"
	dto "grovehub/services/integration/internal/app/dto/connection"
)

type ActionExecutor interface {
	ExecuteSystemMail(context.Context, string, json.RawMessage) (any, error)
}

type SendMailOperation interface {
	SendSystemMail(context.Context, string, dto.SystemMailRequest) (dto.SystemMailReceipt, error)
}
