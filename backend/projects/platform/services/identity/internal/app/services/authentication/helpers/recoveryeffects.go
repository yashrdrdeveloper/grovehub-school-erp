package helpers

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"

	"grovehub/libs/core/utils"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
)

func InvalidateRecovery(ctx context.Context, tokens tokenrepo.Repository, accountID string) error {
	if err := tokens.Invalidate(ctx, accountID, authenticationconstants.PasswordReset); err != nil {
		return err
	}
	return tokens.Invalidate(ctx, accountID, authenticationconstants.ResetGrant)
}

func RecordActivity(ctx context.Context, audit authenticationevents.Recorder, tenant string, accountID string, operation string) error {
	if utils.IsNull(audit) {
		return authenticationevents.ErrUnavailable
	}
	return audit.Record(ctx, tenant, accountID, operation)
}
