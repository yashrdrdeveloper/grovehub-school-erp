package validator_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/account"
	roles "grovehub/services/identity/internal/app/services/account/operations/roles/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	routepolicy "grovehub/services/identity/internal/app/services/security/operations/routepolicy/impl"
)

type catalogPermission struct {
	allowed bool
}

func (p catalogPermission) Require(_ context.Context, code authconstants.PermissionCode) error {
	if !p.allowed || code != authconstants.RoleView {
		return authorization.ErrForbidden
	}
	return nil
}

func (p catalogPermission) Effective(context.Context) ([]authconstants.PermissionCode, error) {
	return nil, nil
}

type catalogReader struct {
	tenant string
	calls  int
}

func (r *catalogReader) ListActive(_ context.Context, tenant string) ([]dto.Role, error) {
	r.calls++
	r.tenant = tenant
	return []dto.Role{{}}, nil
}

func TestRoleCatalogRequiresLivePermissionAndTenant(t *testing.T) {
	reader := &catalogReader{}
	op := roles.New(reader, routepolicy.New(catalogPermission{allowed: true}))
	if _, err := op.Execute(context.Background()); err == nil {
		t.Fatal("anonymous catalog accepted")
	}
	noTenant := session.WithPrincipal(context.Background(), session.Principal{
		AccountID: "account", SessionID: "session", Admin: true,
	})
	if _, err := op.Execute(noTenant); err == nil {
		t.Fatal("tenantless catalog accepted")
	}
	for _, admin := range []bool{false, true} {
		ctx := session.WithPrincipal(context.Background(), session.Principal{
			AccountID: "account", SessionID: "session", TenantID: "tenant", Admin: admin,
		})
		denied := roles.New(reader, routepolicy.New(catalogPermission{}))
		if _, err := denied.Execute(ctx); err != authorization.ErrForbidden {
			t.Fatalf("missing RoleView accepted: %v", err)
		}
		result, err := op.Execute(ctx)
		if err != nil || len(result) != 1 || reader.tenant != "tenant" {
			t.Fatalf("live tenant catalog failed: %v", err)
		}
	}
	if reader.calls != 2 {
		t.Fatalf("unexpected reads: %d", reader.calls)
	}
}
