// Package audit exposes the service bootstrap and explicit client capabilities.
package audit

import (
	"context"
	"net/http"

	"gorm.io/gorm"

	coreevents "grovehub/libs/core/events"
	servicebootstrap "grovehub/services/audit/bootstrap"
	"grovehub/services/audit/client"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
	replay "grovehub/services/audit/internal/app/dto/replay"
)

type Dependencies = servicebootstrap.Dependencies
type Runtime = servicebootstrap.Runtime

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }

type ReplayRequest = replay.Request
type ReplayResult = replay.Result

func Replay(ctx context.Context, db *gorm.DB, source coreevents.ReplaySource, input ReplayRequest) (ReplayResult, error) {
	return bootstrapimpl.Replay(ctx, db, source, input)
}

// NewClient constructs Audit HTTP clients using an explicitly authenticated handler.
func NewClient(handler http.Handler) client.Client {
	return bootstrapimpl.NewClient(handler)
}
