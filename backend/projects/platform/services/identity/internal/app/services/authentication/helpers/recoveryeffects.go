package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
)

func InvalidateRecovery(ctx context.Context, tokens tokenrepo.Repository, accountID string) error {
	if err := tokens.Invalidate(ctx, accountID, entity.PasswordReset); err != nil {
		return err
	}
	return tokens.Invalidate(ctx, accountID, entity.ResetGrant)
}

func RecordActivity(ctx context.Context, audit authenticationevents.Recorder, tenant string, accountID string, operation string) error {
	if utils.IsNull(audit) {
		return authenticationevents.ErrUnavailable
	}
	return audit.Record(ctx, tenant, accountID, operation)
}
