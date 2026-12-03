package impl

import (
	"context"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	"grovehub/services/identity/internal/app/repository/authority"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/logout"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Guarded struct {
	base   func(context.Context) error
	locker authority.Locker
	audit  authenticationevents.Recorder
}

var _ logout.Operation = (*Guarded)(nil)

func NewGuarded(base func(context.Context) error, locker authority.Locker, audit authenticationevents.Recorder) logout.Operation {
	return &Guarded{base: base, locker: locker, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context) error {
	if utils.IsNull(operation.base) {
		return principal.ErrAuthenticationRequired
	}

	return secrets.RecordSelf(ctx, operation.locker, operation.audit, eventconstants.Logout, operation.base)
}
