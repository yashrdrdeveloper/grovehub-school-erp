package impl

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"grovehub/launcher/internal/src/bootstrap"
	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/libs/core/utils"
)

func Run(ctx context.Context, builder bootstrap.Bootstrap) error {
	if ctx == nil {
		return errors.New("application context required")
	}
	if utils.IsNull(builder) {
		return errors.New("application bootstrap required")
	}
	app, err := builder.Build(ctx)
	if err != nil {
		if utils.IsNull(app) {
			return err
		}
		cleanup, cancel := context.WithTimeout(context.Background(), bootstrapconstants.ApplicationShutdownTimeout)
		defer cancel()
		return errors.Join(err, app.Close(cleanup))
	}
	if utils.IsNull(app) {
		return errors.New("application runtime required")
	}
	workerCtx, stop := context.WithCancel(context.WithoutCancel(ctx))
	defer stop()
	err = app.Start(ctx, workerCtx)
	if err == nil && ctx.Err() == nil {
		err = app.Serve(ctx)
	} else if err == nil {
		err = ctx.Err()
	}
	// Serve returns only after HTTP draining. Close joins workers before pools.
	cleanup, cancel := context.WithTimeout(context.Background(), bootstrapconstants.ApplicationShutdownTimeout)
	defer cancel()
	return errors.Join(err, app.Close(cleanup))
}

func RunProcess(builder bootstrap.Bootstrap) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return Run(ctx, builder)
}

func RunDefault(logger *slog.Logger) error { return RunProcess(New(logger)) }
