package helpers

import (
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	corerequest "grovehub/libs/core/request"
	"grovehub/libs/platform/session"
	clientprincipal "grovehub/services/integration/client/principal"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
)

// WithPrincipal adapts either the Integration-owned verified principal used by
// trusted internal callers or the verified session installed by the Platform
// gateway for protected browser routes.
func WithPrincipal(writer http.ResponseWriter, request *http.Request) (*http.Request, bool) {
	if _, ok := clientprincipal.From(request.Context()); ok {
		return request, true
	}
	if actor, ok := session.PrincipalFrom(request.Context()); ok && actor.TenantID != "" && actor.PersonGID != "" {
		ctx := clientprincipal.WithVerifiedPrincipal(request.Context(), clientprincipal.VerifiedPrincipal{
			TenantID: actor.TenantID,
			ActorGID: actor.PersonGID,
		})
		return request.WithContext(ctx), true
	}
	controllerhelpers.WriteError(writer, request, http.StatusForbidden, integrationerrors.Forbidden)
	return nil, false
}

func RequireAdministrator(writer http.ResponseWriter, request *http.Request) bool {
	actor, ok := session.PrincipalFrom(request.Context())
	if ok && actor.Admin {
		return true
	}
	controllerhelpers.WriteError(writer, request, http.StatusForbidden, integrationerrors.Forbidden)
	return false
}

func Run[Request corerequest.Contract, Response any](
	writer http.ResponseWriter,
	request *http.Request,
	config corepipeline.StructConfig[Request, Response],
) {
	verified, ok := WithPrincipal(writer, request)
	if !ok {
		return
	}
	controllerhelpers.RunStruct(writer, verified, config)
}
