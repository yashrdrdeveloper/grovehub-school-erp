package registration

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"

	"grovehub/services/identity/internal/app/entity"
)

// InvitationSender is a narrow delivery-intent interface: it does not own
// registration policy, Foundation Person resolution, or account lifecycle.
type InvitationSender interface {
	Queue(ctx context.Context, account entity.Account, purpose authenticationconstants.TokenPurpose, recipientName string) error
}
