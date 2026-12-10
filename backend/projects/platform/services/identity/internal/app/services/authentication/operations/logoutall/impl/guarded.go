package impl

import (
	"context"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/logoutall"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Guarded struct {
	base   logoutall.Operation
	locker authority.Locker
	audit  authenticationevents.Recorder
}

var _ logoutall.Operation = (*Guarded)(nil)

func NewGuarded(base logoutall.Operation, locker authority.Locker, audit authenticationevents.Recorder) logoutall.Operation {
	return &Guarded{base: base, locker: locker, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) {
		return 0, principal.ErrAuthenticationRequired
	}

	var count int64
	err := secrets.RecordSelf(ctx, operation.locker, operation.audit, eventconstants.LogoutAll, func(tx context.Context) error {
		var err error
		count, err = operation.base.Execute(tx)
		return err
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
