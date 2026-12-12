package action

import (
	"context"
	"encoding/json"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
)

type ActionOperation interface {
	ExecuteAction(context.Context, string, string, providerdto.Action, json.RawMessage) (any, error)
	ExecuteSystemMail(context.Context, string, json.RawMessage) (any, error)
	ConfigureSystemMailSender(context.Context, string, string) error
}
