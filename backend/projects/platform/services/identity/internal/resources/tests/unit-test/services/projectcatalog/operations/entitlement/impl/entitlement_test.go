package impl_test

import (
	"context"
	"errors"
	"testing"

	coredb "grovehub/libs/core/database"
	"grovehub/services/identity/client/projectcatalog"
	serviceimpl "grovehub/services/identity/internal/app/services/projectcatalog/operations/entitlement/impl"
)

func TestSetEntitlementUnavailableWithoutOperationOrValidator(t *testing.T) {
	var nilOperation *serviceimpl.EntitlementSetter
	_, err := nilOperation.SetEntitlement(context.Background(), projectcatalog.EntitlementRequest{})
	if !errors.Is(err, coredb.ErrMissingDatabase) {
		t.Fatalf("nil operation error = %v, want %v", err, coredb.ErrMissingDatabase)
	}

	_, err = (&serviceimpl.EntitlementSetter{}).SetEntitlement(context.Background(), projectcatalog.EntitlementRequest{})
	if !errors.Is(err, coredb.ErrMissingDatabase) {
		t.Fatalf("missing validator error = %v, want %v", err, coredb.ErrMissingDatabase)
	}
}
