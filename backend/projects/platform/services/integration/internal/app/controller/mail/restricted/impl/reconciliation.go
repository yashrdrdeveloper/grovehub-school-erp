package impl

import (
	"context"
	"errors"
	"net/http"
	"time"

	coregateway "grovehub/libs/core/gateway"
	corehttp "grovehub/libs/core/http"
	"grovehub/services/integration/client/mail"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	"grovehub/services/integration/internal/app/controller/mail/restricted"
)

type controller struct {
	client mail.Client
}

func New(client mail.Client) restricted.MailReconciliationController {
	return &controller{client: client}
}

func (c *controller) Search(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	claims, ok := coregateway.WorkloadFrom(r.Context())
	if !ok || claims.Subject != mail.ReconciliationSubject || len(claims.Scopes) != 1 || claims.Scopes[0] != mail.ReconciliationScope || claims.ActorGID != "" || claims.TenantID != "" || claims.SessionID != "" {
		_ = corehttp.WriteErrorContext(r.Context(), w, http.StatusForbidden, integrationerrors.Forbidden)
		return
	}
	var in mail.SearchRequest
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := corehttp.DecodeStrictJSON(r, &in); err != nil {
		_ = corehttp.WriteErrorContext(r.Context(), w, http.StatusBadRequest, integrationerrors.Invalid)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if c.client == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	report, err := c.client.Search(ctx, in)
	if errors.Is(err, mail.ErrInvalidScope) {
		_ = corehttp.WriteErrorContext(ctx, w, http.StatusBadRequest, integrationerrors.Invalid)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	_ = corehttp.WriteSuccess(w, http.StatusOK, report)
}
