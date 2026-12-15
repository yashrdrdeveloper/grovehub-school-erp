package impl

import (
	"context"
	"grovehub/services/identity/internal/app/config"
	sessionrepo "grovehub/services/identity/internal/app/repository/session/impl"
	reconcileimpl "grovehub/services/identity/internal/app/services/authentication/operations/reconciletenant/impl"
	invitation "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	invitationimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/impl"
)

func (b *composition) newReconciliationTask() func(context.Context) {
	return reconcileimpl.New(sessionrepo.NewTenantSessions(b.db), b.tenantState, b.logger).Run
}

func (b *composition) newInvitationWorker(repositories repositories, cfg config.Config) invitation.WorkerRunner {
	return invitationimpl.NewWorker(invitation.WorkerDependencies{
		Repository:  repositories.mail,
		Accounts:    repositories.accounts,
		Tokens:      repositories.tokens,
		Locker:      repositories.authority,
		Assignments: repositories.accountRoles,
		Snapshots:   repositories.authorization,
		Client:      b.integration,
		Config:      cfg,
		TenantState: b.tenantState,
		Unit:        repositories.unit,
		Audit:       b.audit,
	})
}
