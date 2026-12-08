package impl

import (
	corehttp "grovehub/libs/core/http"
	"net/http"
	"strings"

	coreerrors "grovehub/libs/core/errors"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	integrationservices "grovehub/services/integration/internal/app/services/connection"
)

type Controller struct {
	service integrationservices.ConnectionService
}

var _ connectionpublic.ConnectionController = (*Controller)(nil)

func New(service integrationservices.ConnectionService) connectionpublic.ConnectionController {
	return &Controller{service: service}
}

func (c *Controller) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	controllerhelpers.WriteServiceError(w, r, err)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, definition coreerrors.Definition) {
	controllerhelpers.WriteError(w, r, status, definition)
}

func (c *Controller) FinishOAuth(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get(integrationconstants.OAuthErrorQuery) != "" {
		writeError(w, r, http.StatusBadRequest, integrationerrors.Invalid)
		return
	}
	result, err := c.service.FinishOAuth(r.Context(), strings.ToUpper(r.PathValue(integrationconstants.ProviderPathValue)), r.URL.Query().Get(integrationconstants.OAuthCodeQuery), r.URL.Query().Get(integrationconstants.OAuthStateQuery))
	if err != nil {
		c.writeServiceError(w, r, err)
		return
	}
	_ = corehttp.WriteSuccess(w, http.StatusOK, result)
}
