package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func RecordSelf(ctx context.Context, locker authority.Locker, audit authenticationevents.Recorder, operation string, action func(context.Context) error) error {
	if utils.IsNull(action) {
		return principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	if actor.TenantID == "" {
		return action(ctx)
	}
	if utils.IsNull(locker) {
		return principal.ErrAuthenticationRequired
	}

	return locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		if err := action(tx); err != nil {
			return err
		}
		return RecordActivity(tx, audit, actor.TenantID, actor.AccountID, operation)
	})
}
