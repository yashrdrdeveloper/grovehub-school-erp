package impl_test

import (
	"context"
	"errors"
	"testing"

	coredb "grovehub/libs/core/database"
	"grovehub/services/identity/client/projectcatalog"
	serviceimpl "grovehub/services/identity/internal/app/services/projectcatalog/operations/activate/impl"
)

func TestActivateUnavailableWithoutOperationOrValidator(t *testing.T) {
	var nilOperation *serviceimpl.Activation
	_, err := nilOperation.Activate(context.Background(), projectcatalog.ActivationRequest{})
	if !errors.Is(err, coredb.ErrMissingDatabase) {
		t.Fatalf("nil operation error = %v, want %v", err, coredb.ErrMissingDatabase)
	}

	_, err = (&serviceimpl.Activation{}).Activate(context.Background(), projectcatalog.ActivationRequest{})
	if !errors.Is(err, coredb.ErrMissingDatabase) {
		t.Fatalf("missing validator error = %v, want %v", err, coredb.ErrMissingDatabase)
	}
}
