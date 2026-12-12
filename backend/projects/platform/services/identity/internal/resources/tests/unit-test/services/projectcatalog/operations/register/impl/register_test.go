package impl_test

import (
	"context"
	"errors"
	"testing"

	coredb "grovehub/libs/core/database"
	"grovehub/services/identity/client/projectcatalog"
	serviceimpl "grovehub/services/identity/internal/app/services/projectcatalog/operations/register/impl"
)

func TestRegisterUnavailableWithoutOperationOrValidator(t *testing.T) {
	var nilOperation *serviceimpl.Registration
	_, err := nilOperation.Register(context.Background(), projectcatalog.Request{})
	if !errors.Is(err, coredb.ErrMissingDatabase) {
		t.Fatalf("nil operation error = %v, want %v", err, coredb.ErrMissingDatabase)
	}

	_, err = (&serviceimpl.Registration{}).Register(context.Background(), projectcatalog.Request{})
	if !errors.Is(err, coredb.ErrMissingDatabase) {
		t.Fatalf("missing validator error = %v, want %v", err, coredb.ErrMissingDatabase)
	}
}
