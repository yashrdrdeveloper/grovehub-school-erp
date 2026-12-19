package launcher

import (
	"context"
	"log/slog"
	"os"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/bootstrap/impl"
)

func Run(ctx context.Context) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	return impl.Run(ctx, impl.New(logger))
}
