package registration

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

// InvitationSender is a narrow delivery-intent interface: it does not own
// registration policy, Foundation Person resolution, or account lifecycle.
type InvitationSender interface {
	Queue(ctx context.Context, account entity.Account, purpose entity.TokenPurpose, recipientName string) error
}
