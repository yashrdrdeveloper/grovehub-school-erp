// Package audit exposes the service bootstrap and compatibility entry points.
package audit

import (
	"context"
	"errors"
	"net/http"
	"gorm.io/gorm"
	"grovehub/libs/platform/session"
	producer "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
	receiptcontroller "grovehub/services/audit/internal/app/controller/receipt/restricted/impl"
	"grovehub/services/audit/internal/app/routes"
	projectclient "grovehub/services/audit/client/projectactivity"
	projectclientimpl "grovehub/services/audit/internal/app/client/projectactivity/impl"
	projectcontroller "grovehub/services/audit/internal/app/controller/projectactivity/restricted/impl"
	projectrepo "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	projectservice "grovehub/services/audit/internal/app/services/projectactivity/impl"
	receiptclient "grovehub/services/audit/client/receipt"
	receiptclientimpl "grovehub/services/audit/internal/app/client/receipt/impl"
	receiptqueries "grovehub/services/audit/internal/app/repository/receipt/constants"
	schemaqueries "grovehub/services/audit/internal/app/repository/schema/constants"
	receiptrepo "grovehub/services/audit/internal/app/repository/receipt/impl"
	receiptservice "grovehub/services/audit/internal/app/services/receipt/impl"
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

// RegisterScopedHTTP mounts independently authorized project activity and receipt routes.
// The audit database must already be migrated; runtime never creates tables.
func RegisterScopedHTTP(mux *http.ServeMux, db *gorm.DB, verifier authorization.Verifier) error {
	if mux == nil || db == nil || db.Config == nil || db.Statement == nil || verifier == nil {
		return errors.New("scoped audit dependencies required")
	}
	if err := db.Exec(receiptqueries.Check).Error; err != nil {
		return err
	}
	if err := db.Exec(schemaqueries.ProjectActivityQuery).Error; err != nil {
		return err
	}
	routes.RegisterScopedReceiptHTTP(mux, receiptcontroller.New(receiptservice.New(receiptrepo.New(db)), verifier))
	routes.RegisterProjectActivityHTTP(mux,projectcontroller.New(projectservice.New(projectrepo.New(db)),verifier))
	return nil
}

func NewReceiptClient(handler http.Handler) receiptclient.Client {
	return receiptclientimpl.New(handler)
}

func NewProjectActivityClient(handler http.Handler) projectclient.Client {
	return projectclientimpl.New(handler)
}
