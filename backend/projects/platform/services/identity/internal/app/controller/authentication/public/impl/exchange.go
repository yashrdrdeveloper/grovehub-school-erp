package impl

import (
	"context"

	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/transport/cookies"
)

func (controller *Controller) exchange(writer http.ResponseWriter, request *http.Request, prefix string, purpose string, cookie string, path string) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.EmptyRequest, dto.GrantResult]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
			grant, err := controller.service.Exchange(ctx, controller.cookies.Proof(request, prefix), purpose)
			if err != nil {
				return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
			}
			csrf, err := secrets.NewSecret(32)
			if err != nil {
				return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
			}
			controller.cookies.SetGrant(writer, cookie, path, grant.Secret)
			http.SetCookie(writer, &http.Cookie{
				Name:     cookies.CSRFName,
				Value:    csrf,
				Path:     cookies.SessionPath,
				MaxAge:   cookies.GrantMaxAge,
				Secure:   true,
				SameSite: http.SameSiteStrictMode,
			})
			return corepipeline.OK(grant.Data), nil
		},
	})
}

func (controller *Controller) RecoveryExchange(writer http.ResponseWriter, request *http.Request) {
	controller.exchange(writer, request, "Recovery", authconstants.RecoveryPurpose, cookies.ResetCookie, cookies.ResetGrantPath)
}

func (controller *Controller) InvitationExchange(writer http.ResponseWriter, request *http.Request) {
	controller.exchange(writer, request, "Invitation", authconstants.InvitationPurpose, cookies.SetupCookie, cookies.SetupGrantPath)
}
