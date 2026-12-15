package identityproof

import (
	"bytes"
	"context"
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/internal/src/constants"
)

type trackedWriter struct {
	header    http.Header
	body      bytes.Buffer
	committed bool
	status    int
}

func newTrackedWriter(writer http.ResponseWriter) *trackedWriter {
	return &trackedWriter{header: writer.Header().Clone()}
}

func (w *trackedWriter) Header() http.Header { return w.header }

func (w *trackedWriter) WriteHeader(status int) {
	if !w.committed {
		w.committed = true
		w.status = status
	}
}

func (w *trackedWriter) Write(data []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(data)
}

func (w *trackedWriter) applyHeaders(writer http.ResponseWriter) {
	for name := range writer.Header() {
		writer.Header().Del(name)
	}
	for name, values := range w.header {
		for _, value := range values {
			writer.Header().Add(name, value)
		}
	}
}

func (w *trackedWriter) writeTo(writer http.ResponseWriter) {
	w.applyHeaders(writer)
	if !w.committed {
		return
	}
	writer.WriteHeader(w.status)
	_, _ = writer.Write(w.body.Bytes())
}

func Adapt(writer http.ResponseWriter, request *http.Request, policy bootstrap.RoutePolicy, ctx context.Context, adapter func(http.ResponseWriter, *http.Request, bootstrap.RoutePolicy, context.Context) bool) bool {
	if utils.IsNull(writer) {
		return false
	}
	if request == nil || request.Context() == nil || ctx == nil || ctx.Err() != nil || request.Context().Err() != nil || adapter == nil {
		http.Error(writer, constants.IdentityProofRejected, http.StatusForbidden)
		return false
	}
	tracked := newTrackedWriter(writer)
	accepted := adapter(tracked, request, policy, ctx)
	if ctx.Err() != nil || request.Context().Err() != nil {
		if tracked.committed && tracked.status >= http.StatusBadRequest {
			tracked.writeTo(writer)
		} else {
			http.Error(writer, constants.IdentityProofRejected, http.StatusForbidden)
		}
		return false
	}
	if accepted && !tracked.committed {
		tracked.applyHeaders(writer)
		return true
	}
	if tracked.committed && tracked.status >= http.StatusBadRequest {
		tracked.writeTo(writer)
		return false
	}
	http.Error(writer, constants.IdentityProofRejected, http.StatusForbidden)
	return false
}

var _ http.ResponseWriter = (*trackedWriter)(nil)
