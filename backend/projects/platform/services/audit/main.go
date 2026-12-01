// Package audit exposes the service bootstrap and explicit client capabilities.
package audit

import (
	"context"
	"net/http"

	"gorm.io/gorm"

	"grovehub/libs/platform/authorization"
	"grovehub/services/audit/client"
	producer "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
	replay "grovehub/services/audit/internal/app/dto/replay"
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
func NewProducer(store messaging.EventStore, policy producer.Policy) producer.Client {
	return bootstrapimpl.NewProducer(store, policy)
}

type ReplayRequest = replay.Request
type ReplayResult = replay.Result

func Replay(ctx context.Context, db *gorm.DB, source messaging.ReplaySource, input ReplayRequest) (ReplayResult, error) {
	return bootstrapimpl.Replay(ctx, db, source, input)
}

// RegisterHTTP mounts protected routes on the service mux and independently authorized
// restricted routes on both the service and owner-authenticated muxes.
func RegisterHTTP(mux, ownedMux *http.ServeMux, runtime Module, db *gorm.DB, verifier authorization.Verifier) error {
	return bootstrapimpl.RegisterHTTP(mux, ownedMux, runtime, db, verifier)
}

// NewClient constructs Audit HTTP clients using an explicitly authenticated handler.
func NewClient(handler http.Handler) client.Client {
	return bootstrapimpl.NewClient(handler)
}
