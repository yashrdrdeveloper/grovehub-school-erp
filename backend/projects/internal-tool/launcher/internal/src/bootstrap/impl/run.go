package impl

import (
	"context"
	"errors"
	"time"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/bootstrap"
)

func Run(ctx context.Context, builder bootstrap.Bootstrap) error {
	if ctx == nil || builder == nil {
		return errors.New("Internal Tool application context and bootstrap are required")
	}
	application, err := builder.Build(ctx)
	if err != nil {
		return err
	}
	if application == nil {
		return errors.New("Internal Tool application runtime is required")
	}
	workers, cancelWorkers := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelWorkers()
	if err := application.Start(ctx, workers); err != nil {
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return errors.Join(err, application.Close(cleanup))
	}
	serveErr := application.Serve(ctx)
	cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return errors.Join(serveErr, application.Close(cleanup))
}
