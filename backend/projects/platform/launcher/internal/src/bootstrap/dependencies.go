package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/server"
)

// Dependencies contains only process-level adapters. Platform service wiring is
// owned by the ordered bootstrap registry in Launcher.
type Dependencies struct {
	OpenDatabase      func(context.Context) (*gorm.DB, error)
	OpenAuditDatabase func(context.Context, *gorm.DB) (*gorm.DB, func(), error)
	NewServer         func(string, http.Handler, *slog.Logger, *atomic.Bool) server.Server
}
