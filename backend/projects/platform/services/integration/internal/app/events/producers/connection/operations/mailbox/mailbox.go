package mailbox

import (
	"context"

	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type Operation interface {
	Publish(context.Context, connectiondto.MailboxChanged) error
}
