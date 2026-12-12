package impl

import (
	"context"
	"errors"
	"net/http"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	"grovehub/services/integration/client/mail"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	communicationconstants "grovehub/services/integration/internal/app/constants/communication"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	"grovehub/services/integration/internal/app/controller/mail/restricted"
	maildto "grovehub/services/integration/internal/app/dto/mail"
)

type controller struct{ client mail.Client }

var _ restricted.MailReconciliationController = (*controller)(nil)

func New(client mail.Client) restricted.MailReconciliationController {
	return &controller{client: client}
}

func (c *controller) Search(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(integrationconstants.CacheControlHeader, integrationconstants.NoStoreCacheControl)
	execution, err := scope.Require(request.Context(), scope.Target{Level: scope.Platform}, mail.ReconciliationScope)
	if err != nil || execution.PrincipalType != scope.Workload || execution.CallerProjectID != "" {
		controllerhelpers.WriteError(writer, request, http.StatusForbidden, integrationerrors.Forbidden)
		return
	}
	controllerhelpers.RunStruct(writer, request, corepipeline.StructConfig[maildto.SearchHTTPRequest, maildto.Report]{
		MaxBodyBytes: communicationconstants.MaximumRequestBodyBytes,
		Service: func(ctx context.Context, input maildto.SearchHTTPRequest) (corepipeline.Result[maildto.Report], error) {
			if c.client == nil {
				return corepipeline.Result[maildto.Report]{}, coreerrors.Wrap(
					coreerrors.NewDefinition(integrationerrors.NotReady.Code(), integrationerrors.NotReady.Message(), http.StatusServiceUnavailable),
					errors.New("mail reconciliation client is unavailable"),
				)
			}
			callContext, cancel := context.WithTimeout(ctx, communicationconstants.SearchTimeout)
			defer cancel()
			report, err := c.client.Search(callContext, input.RequestBody)
			if errors.Is(err, mail.ErrInvalidScope) {
				return corepipeline.Result[maildto.Report]{}, coreerrors.Wrap(
					coreerrors.NewDefinition(integrationerrors.Invalid.Code(), integrationerrors.Invalid.Message(), http.StatusBadRequest), err)
			}
			if err != nil {
				return corepipeline.Result[maildto.Report]{}, coreerrors.Wrap(
					coreerrors.NewDefinition(integrationerrors.NotReady.Code(), integrationerrors.NotReady.Message(), http.StatusServiceUnavailable), err)
			}
			return corepipeline.OK(report), nil
		},
	})
}
