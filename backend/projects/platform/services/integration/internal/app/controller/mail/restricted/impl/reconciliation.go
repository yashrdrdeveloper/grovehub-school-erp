package impl

import (
	"context"
	"errors"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/platform/scope"
	"grovehub/services/integration/client/mail"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	communicationconstants "grovehub/services/integration/internal/app/constants/communication"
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
	w.Header().Set(integrationconstants.CacheControlHeader, integrationconstants.NoStoreCacheControl)
	execution, err := scope.Require(r.Context(), scope.Target{Level: scope.Platform}, mail.ReconciliationScope)
	if err != nil || execution.PrincipalType != scope.Workload || execution.CallerProjectID != "" {
		_ = corehttp.WriteErrorContext(r.Context(), w, http.StatusForbidden, integrationerrors.Forbidden)
		return
	}
	var in mail.SearchRequest
	r.Body = http.MaxBytesReader(w, r.Body, communicationconstants.MaximumRequestBodyBytes)
	if err := corehttp.DecodeStrictJSON(r, &in); err != nil {
		_ = corehttp.WriteErrorContext(r.Context(), w, http.StatusBadRequest, integrationerrors.Invalid)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), communicationconstants.SearchTimeout)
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
