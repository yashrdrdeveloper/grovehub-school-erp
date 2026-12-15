package identityproof

import (
	"context"
	"net/http"

	"grovehub/libs/platform/bootstrap"
)

type trackedWriter struct {
	http.ResponseWriter
	committed bool
}

func (w *trackedWriter) WriteHeader(status int) {
	if !w.committed {
		w.committed = true
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *trackedWriter) Write(data []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *trackedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func Adapt(writer http.ResponseWriter, request *http.Request, policy bootstrap.RoutePolicy, ctx context.Context, adapter func(http.ResponseWriter, *http.Request, bootstrap.RoutePolicy, context.Context) bool) bool {
	if writer == nil || request == nil || ctx == nil || ctx.Err() != nil || adapter == nil {
		return false
	}
	tracked := &trackedWriter{ResponseWriter: writer}
	if adapter(tracked, request, policy, ctx) {
		return true
	}
	if !tracked.committed {
		http.Error(writer, "identity proof rejected", http.StatusForbidden)
	}
	return false
}
