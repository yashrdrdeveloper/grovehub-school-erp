package impl

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Guarded struct {
	base     reauthenticate.Operation
	accounts accountrepo.Reader
	locker   authority.Locker
	audit    authenticationevents.Recorder
}

var _ reauthenticate.Operation = (*Guarded)(nil)

func NewGuarded(base reauthenticate.Operation, accounts accountrepo.Reader, locker authority.Locker, audit authenticationevents.Recorder) reauthenticate.Operation {
	return &Guarded{base: base, accounts: accounts, locker: locker, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context, password string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) {
		return principal.ErrAuthenticationRequired
	}

	err := secrets.RecordSelf(ctx, operation.locker, operation.audit, eventconstants.Reauthenticated, func(tx context.Context) error { return operation.base.Execute(tx, password) })
	if errors.Is(err, authentication.ErrInvalidCredentials) {
		secrets.RecordRejectedReauthentication(ctx, operation.accounts, operation.locker, operation.audit)
	}
	return err
}
