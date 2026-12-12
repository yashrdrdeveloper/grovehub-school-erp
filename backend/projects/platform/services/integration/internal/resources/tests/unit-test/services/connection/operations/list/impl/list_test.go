package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/list/impl"
	"testing"
)

func TestListReturnsEmptyWithoutStrategy(t *testing.T) {
	operation := &serviceimpl.ListOperation{}
	if connections, err := operation.List(context.Background(), "tenant", "person"); err != nil || connections != nil {
		t.Fatalf("List without strategy = (%v, %v), want (nil, nil)", connections, err)
	}
}
