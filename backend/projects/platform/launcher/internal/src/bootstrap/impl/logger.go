package impl

import (
	"io"
	"log/slog"
	"os"

	configconstants "grovehub/launcher/internal/src/config/constants"
	corelogging "grovehub/libs/core/logging"
)

func NewLogger(output io.Writer) (*slog.Logger, error) {
	levels, err := corelogging.ParseLevels(os.Getenv(configconstants.LogLevelsEnv))
	if err != nil {
		return nil, err
	}

	jsonHandler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	return slog.New(corelogging.NewLevelFilterHandler(jsonHandler, levels)), nil
}
