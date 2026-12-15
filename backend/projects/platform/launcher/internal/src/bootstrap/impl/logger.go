package impl

import (
	"io"
	"log/slog"

	"grovehub/launcher/internal/src/config"
	corelogging "grovehub/libs/core/logging"
)

func NewLogger(output io.Writer) (*slog.Logger, error) {
	value, err := config.LogLevelsFromEnv()
	if err != nil {
		return nil, err
	}
	levels, err := corelogging.ParseLevels(value)
	if err != nil {
		return nil, err
	}

	jsonHandler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	return slog.New(corelogging.NewLevelFilterHandler(jsonHandler, levels)), nil
}
