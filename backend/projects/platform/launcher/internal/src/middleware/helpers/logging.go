package helpers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"grovehub/launcher/internal/src/middleware/constants"
	corehttp "grovehub/libs/core/http"
	coretelemetry "grovehub/libs/core/telemetry"
)

func RecordLog(logger *slog.Logger, ctx context.Context, request *http.Request, route string, recorder *Recorder, duration time.Duration) {
	coretelemetry.Logger(logger, ctx).Log(
		ctx,
		corehttp.LevelForStatus(recorder.Status),
		constants.RequestCompletedMessage,
		slog.Group(
			constants.RequestLogGroup,
			constants.MethodLogKey, request.Method,
			constants.RouteLogKey, route,
			constants.PathLogKey, request.URL.Path,
			constants.ContentLengthLogKey, request.ContentLength,
		),
		slog.Group(
			constants.ResponseLogGroup,
			constants.StatusLogKey, recorder.Status,
			constants.BytesLogKey, recorder.Bytes,
		),
		constants.DurationMillisecondsLogKey, duration.Milliseconds(),
	)
}
