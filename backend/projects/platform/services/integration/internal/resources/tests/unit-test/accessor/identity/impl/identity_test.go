package impl_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/session"
	integrationbootstrap "grovehub/services/integration/bootstrap"
)

type accessVerifier struct{}

func (accessVerifier) VerifyAccess(context.Context, string) (session.Principal, error) {
	return session.Principal{AccountID: "account", SessionID: "session", SessionGeneration: 1}, nil
}

func TestIdentityAccessorResolvesOnlyWhenUsed(t *testing.T) {
	calls := 0
	accessor := integrationbootstrap.NewIdentityAccessor(func() session.AccessVerifier {
		calls++
		return accessVerifier{}
	})
	if calls != 0 {
		t.Fatalf("Identity resolver called during Integration composition: %d", calls)
	}
	if accessor.AccessVerifier() == nil {
		t.Fatal("Identity verifier was not resolved")
	}
	if calls != 1 {
		t.Fatalf("Identity resolver calls = %d, want 1", calls)
	}
}
