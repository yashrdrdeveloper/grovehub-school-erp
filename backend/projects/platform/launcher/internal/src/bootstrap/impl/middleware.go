package impl

import (
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	launchercontroller "grovehub/launcher/internal/src/controller"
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
			route := strings.TrimSpace(request.Pattern)
			route = strings.TrimPrefix(route, request.Method+middlewareconstants.RoutePatternSeparator)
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

func NewApplicationHandler(logger *slog.Logger, gateway, health http.Handler, draining, started *atomic.Bool) http.Handler {
	edge := newEdgeHandler(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (r.URL.Path == launchercontroller.HealthRoute || r.URL.Path == launchercontroller.ReadyRoute) {
			health.ServeHTTP(w, r)
			return
		}
		if !started.Load() || draining.Load() {
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		gateway.ServeHTTP(w, r)
	}))
	return edge
}
