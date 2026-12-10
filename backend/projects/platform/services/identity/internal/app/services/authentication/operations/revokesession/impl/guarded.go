package impl

import (
	"context"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/revokesession"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Guarded struct {
	base   revokesession.Operation
	locker authority.Locker
	audit  authenticationevents.Recorder
}

var _ revokesession.Operation = (*Guarded)(nil)

func NewGuarded(base revokesession.Operation, locker authority.Locker, audit authenticationevents.Recorder) revokesession.Operation {
	return &Guarded{base: base, locker: locker, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context, sessionID string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) {
		return principal.ErrAuthenticationRequired
	}

	return secrets.RecordSelf(ctx, operation.locker, operation.audit, eventconstants.SessionRevoked, func(tx context.Context) error { return operation.base.Execute(tx, sessionID) })
}
