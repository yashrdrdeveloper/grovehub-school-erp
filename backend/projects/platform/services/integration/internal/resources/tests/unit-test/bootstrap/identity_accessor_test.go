package bootstrap_test

import (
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
