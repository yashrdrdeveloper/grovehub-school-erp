package serve

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
	configconstants "grovehub/launcher/internal/src/config/constants"
	launchconstants "grovehub/launcher/internal/src/constants"
	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
	serveconstants "grovehub/launcher/internal/src/strategies/serve/constants"
	coretelemetry "grovehub/libs/core/telemetry"
	"grovehub/libs/platform/command"
)

type Dependencies struct {
	Logger     func(io.Writer) (*slog.Logger, error)
	Initialize func(context.Context, *slog.Logger) coretelemetry.Shutdown
	Run        func(*slog.Logger) error
}

// @Strategy
type strategy struct {
	dependencies Dependencies
}

func New(run func(*slog.Logger) error) command.Command {
	return NewWithDependencies(Dependencies{
		Logger:     bootstrapimpl.NewLogger,
		Initialize: coretelemetry.Initialize,
		Run:        run,
	})
}

func NewWithDependencies(dependencies Dependencies) command.Command {
	return &strategy{dependencies: dependencies}
}

func (s *strategy) Run(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	if ctx == nil || ctx.Err() != nil {
		return commandconstants.ExitFailure
	}
	if len(args) != 0 {
		_, _ = fmt.Fprintln(diagnostics, serveconstants.UsageMessage)
		return commandconstants.ExitUsage
	}
	if s.dependencies.Logger == nil || s.dependencies.Initialize == nil || s.dependencies.Run == nil {
		_, _ = fmt.Fprintln(diagnostics, serveconstants.ConfigurationRequiredMessage)
		return commandconstants.ExitFailure
	}

	logger, err := s.dependencies.Logger(output)
	if err != nil {
		_, _ = fmt.Fprintf(diagnostics, configconstants.InvalidLogLevelsErrorFormat, err)
		return commandconstants.ExitFailure
	}

	shutdownTelemetry := s.dependencies.Initialize(ctx, logger)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), serveconstants.TelemetryShutdownTimeout)
		defer cancel()

		if err := shutdownTelemetry(ctx); err != nil {
			logger.Error(
				serveconstants.TelemetryShutdownMessage,
				launchconstants.ServiceLogKey, coretelemetry.ServiceLauncherEdge.Name,
				launchconstants.ErrorLogKey, err,
			)
		}
	}()

	logger.Info(
		serveconstants.StartingMessage,
		launchconstants.ServiceLogKey, coretelemetry.ServiceLauncherEdge.Name,
		launchconstants.ServiceKeyLogKey, coretelemetry.ServiceLauncherEdge.Key,
		launchconstants.PhaseLogKey, serveconstants.LauncherPhase,
	)

	if err := s.dependencies.Run(logger); err != nil {
		logger.Error(
			serveconstants.StoppedWithErrorMessage,
			launchconstants.ServiceLogKey, coretelemetry.ServiceLauncherEdge.Name,
			launchconstants.ErrorLogKey, err,
		)
		return commandconstants.ExitFailure
	}

	return commandconstants.ExitSuccess
}
