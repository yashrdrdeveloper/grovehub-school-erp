// Package audit exposes the service bootstrap and compatibility entry points.
package audit

import (
	"context"
	"net/http"
	"gorm.io/gorm"
	"grovehub/libs/platform/session"
	producer "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
	projectclient "grovehub/services/audit/client/projectactivity"
	receiptclient "grovehub/services/audit/client/receipt"
	"grovehub/services/registry/client/authorization"
	"grovehub/services/audit/internal/app/services/replay"
	"grovehub/services/infrastructure/client/messaging"
	"log/slog"
)

type Module = bootstrap.Runtime
type Dependencies = bootstrap.Dependencies
type Service = bootstrap.Service

// Bootstrap is the common typed service entry point.
func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

// New is a compatibility adapter for callers migrating to Bootstrap().Build.
func New(logger *slog.Logger, db *gorm.DB, events messaging.MessagingClient, access session.ProtectedRouteAuthorizer) (Module, error) {
	return Bootstrap().Build(Dependencies{Logger: logger, DB: db, Events: events, Access: access})
}

// Migrate is a compatibility adapter for callers migrating to Bootstrap().Migration.
func Migrate(ctx context.Context, db *gorm.DB) error {
	return Bootstrap().Migration().Run(ctx, db)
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
