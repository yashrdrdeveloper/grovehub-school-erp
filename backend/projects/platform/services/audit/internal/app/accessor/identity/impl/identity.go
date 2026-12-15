package impl

import (
	"context"

	"grovehub/libs/platform/session"
	"grovehub/services/audit/internal/app/accessor/identity"
	errorconstants "grovehub/services/audit/internal/app/constants/error"
	identitypermissions "grovehub/services/identity/client/permissions"
)

type identityAccessor struct {
	client    identitypermissions.Client
	registrar identitypermissions.Registrar
	verifier  session.AccessVerifier
}

var _ identity.Accessor = (*identityAccessor)(nil)

func New(client identitypermissions.Client, registrar identitypermissions.Registrar, verifier session.AccessVerifier) identity.Accessor {
	return &identityAccessor{client: client, registrar: registrar, verifier: verifier}
}

func (a *identityAccessor) Register(ctx context.Context, request identity.Registration) (identity.RegistrationResult, error) {
	if a == nil || a.registrar == nil {
		return identity.RegistrationResult{}, errorconstants.ErrIdentityPermissionRegistrarUnavailable
	}
	return a.registrar.Register(ctx, request)
}

func (a *identityAccessor) AccessVerifier() session.AccessVerifier {
	if a == nil {
		return nil
	}
	return a.verifier
}
