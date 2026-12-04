package impl

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/bootstrap/workers"
	sessionrepo "grovehub/services/identity/internal/app/repository/session/impl"
	reconcileimpl "grovehub/services/identity/internal/app/services/authentication/operations/reconciletenant/impl"
)

func StartTenantSessionReconciler(parent context.Context, logger *slog.Logger, db *gorm.DB, lookup session.TenantStateLookup) func() {
	if utils.IsNull(parent) || utils.IsNull(db) || utils.IsNull(lookup) {
		return func() {}
	}
	worker := reconcileimpl.New(sessionrepo.NewTenantSessions(db), lookup, logger)
	return workers.Start(parent, worker).Close
}
