package impl

import (
	"log/slog"
	"net/http"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	middlewareconstants "grovehub/launcher/internal/src/middleware/constants"
	observability "grovehub/launcher/internal/src/middleware/observability/impl"
	headercontext "grovehub/libs/core/headercontext"
	coretelemetry "grovehub/libs/core/telemetry"
)

func newEdgeHandler(logger *slog.Logger, handler http.Handler) http.Handler {
	edgeService := coretelemetry.ServiceLauncherEdge
	return otelhttp.NewHandler(
		observability.New(logger).Wrap(headercontext.Middleware(handler)),
		"grovehub.edge",
		otelhttp.WithTracerProvider(coretelemetry.TracerProvider(edgeService.Key)),
		otelhttp.WithMeterProvider(coretelemetry.MeterProvider(edgeService.Key)),
		otelhttp.WithSpanNameFormatter(func(_ string, request *http.Request) string {
			route := strings.TrimSpace(request.URL.Path)
			if route == "" {
				route = middlewareconstants.UnmatchedRouteLabel
			}
			return edgeService.Name + " " + request.Method + " " + route
		}),
		otelhttp.WithSpanOptions(trace.WithAttributes(
			attribute.String("grovehub.service.key", edgeService.Key),
			attribute.String("grovehub.service.display_name", edgeService.Name),
		)),
	)
}
