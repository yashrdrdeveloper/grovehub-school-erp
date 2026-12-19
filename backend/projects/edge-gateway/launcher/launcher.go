package launcher

import (
	"context"
	"log/slog"
	"os"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/bootstrap/impl"
)

func Run(ctx context.Context) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	return impl.New(logger).Run(ctx)
}
