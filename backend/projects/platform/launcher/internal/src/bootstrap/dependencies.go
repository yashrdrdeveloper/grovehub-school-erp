package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"

	"google.golang.org/grpc"
	"gorm.io/gorm"

	"grovehub/launcher/internal/src/server"
)

// Dependencies contains only process-level adapters. Platform service wiring is
// owned by the ordered bootstrap registry in Launcher.
type Dependencies struct {
	OpenServiceDatabase func(context.Context, string) (*gorm.DB, error)
	NewServer           func(string, http.Handler, *slog.Logger, *atomic.Bool) server.Server
	NewGRPCServer       func(string, string, http.Handler, *grpc.Server, *slog.Logger, *atomic.Bool) server.Server
}
