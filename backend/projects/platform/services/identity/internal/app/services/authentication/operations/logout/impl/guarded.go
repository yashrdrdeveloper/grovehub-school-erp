package impl

import (
	"context"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/logout"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Guarded struct {
	base   logout.Operation
	locker authority.Locker
	audit  authenticationevents.Recorder
}

var _ logout.Operation = (*Guarded)(nil)

func NewGuarded(base logout.Operation, locker authority.Locker, audit authenticationevents.Recorder) logout.Operation {
	return &Guarded{base: base, locker: locker, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) {
		return principal.ErrAuthenticationRequired
	}

	return secrets.RecordSelf(ctx, operation.locker, operation.audit, eventconstants.Logout, operation.base.Execute)
}
