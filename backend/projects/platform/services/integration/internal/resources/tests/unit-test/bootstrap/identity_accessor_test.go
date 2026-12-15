package bootstrap_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/session"
	"grovehub/services/integration/bootstrap"
)

func TestIdentityAccessorResolvesLazily(t *testing.T) {
	resolved := false
	accessor := bootstrap.NewIdentityAccessor(func() session.AccessVerifier {
		resolved = true
		return nil
	})

	if resolved {
		t.Fatal("Identity verifier resolved during Integration composition")
	}
	if verifier := accessor.AccessVerifier(); verifier != nil {
		t.Fatalf("unexpected verifier: %T", verifier)
	}
	if !resolved {
		t.Fatal("Identity verifier was not resolved when requested")
	}
}

type nilVerifier struct{}

func (*nilVerifier) VerifyAccess(context.Context, string) (session.Principal, error) {
	panic("typed nil verifier used")
}

func TestIdentityAccessorRejectsMissingAndTypedNil(t *testing.T) {
	var typedNil *nilVerifier
	for _, resolve := range []func() session.AccessVerifier{nil, func() session.AccessVerifier { return nil }, func() session.AccessVerifier { return typedNil }} {
		if got := bootstrap.NewIdentityAccessor(resolve).AccessVerifier(); got != nil {
			t.Fatalf("unexpected verifier %T", got)
		}
	}
}
