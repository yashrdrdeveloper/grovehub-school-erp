// Package audit exposes the service bootstrap and explicit client capabilities.
package audit

import (
	"context"
	"net/http"
	"gorm.io/gorm"
	producer "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
	projectclient "grovehub/services/audit/client/projectactivity"
	receiptclient "grovehub/services/audit/client/receipt"
	"grovehub/services/registry/client/authorization"
	"grovehub/services/audit/internal/app/services/replay"
	"grovehub/services/infrastructure/client/messaging"
)

type Module = bootstrap.Runtime
type Dependencies = bootstrap.Dependencies
type Service = bootstrap.Service

// Bootstrap is the common typed service entry point.
func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

// NewProducer constructs the Audit producer without starting its runtime.
func NewProducer(store messaging.EventStore) producer.Client {
	return bootstrapimpl.NewProducer(store)
}

type ReplayRequest = replay.Request
type ReplayResult = replay.Result

func Replay(ctx context.Context, db *gorm.DB, source messaging.ReplaySource, input ReplayRequest) (ReplayResult, error) {
	return bootstrapimpl.Replay(ctx, db, source, input)
}

// RegisterScopedHTTP mounts the service-owned restricted routes.
func RegisterScopedHTTP(mux *http.ServeMux, db *gorm.DB, verifier authorization.Verifier) error {
	return bootstrapimpl.RegisterScopedHTTP(mux, db, verifier)
}

func NewReceiptClient(handler http.Handler) receiptclient.Client {
	return bootstrapimpl.NewReceiptClient(handler)
}

func NewProjectActivityClient(handler http.Handler) projectclient.Client {
	return bootstrapimpl.NewProjectActivityClient(handler)
}
