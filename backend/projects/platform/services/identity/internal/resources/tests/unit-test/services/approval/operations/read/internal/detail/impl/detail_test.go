package impl_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/services/identity/internal/app/services/approval/operations/read/impl"
	"grovehub/services/identity/internal/app/services/authorization"
)

func TestReadRejectsMissingDetailOperation(t *testing.T) {
	reader := impl.New(nil, nil, nil)
	_, err := reader.Detail(context.Background(), "request-id")
	if !errors.Is(err, authorization.ErrUnavailable) {
		t.Fatalf("missing detail operation error = %v, want %v", err, authorization.ErrUnavailable)
	}
}
