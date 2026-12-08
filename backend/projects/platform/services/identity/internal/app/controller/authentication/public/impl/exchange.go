package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
	cookiehelpers "grovehub/services/identity/internal/app/transport/cookies/helpers"
)

func (controller *Controller) exchange(writer http.ResponseWriter, request *http.Request, prefix string, purpose string, cookie string, path string) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.GrantResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
		grant, err := controller.service.Exchange(ctx, controller.cookies.Proof(request, prefix), purpose)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		csrf, err := secrets.NewSecret(constants.CSRFSecretBytes)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		controller.cookies.SetGrant(writer, cookie, path, grant.Secret)
		cookiehelpers.WriteCSRF(writer, csrf, cookieconstants.GrantMaxAge)
		return corepipeline.OK(grant.Data), nil
	}))
}

func (controller *Controller) RecoveryExchange(writer http.ResponseWriter, request *http.Request) {
	controller.exchange(writer, request, constants.RecoveryProofPrefix, authconstants.RecoveryPurpose, cookies.ResetCookie, cookieconstants.ResetGrantPath)
}

func (controller *Controller) InvitationExchange(writer http.ResponseWriter, request *http.Request) {
	controller.exchange(writer, request, constants.InvitationProofPrefix, authconstants.InvitationPurpose, cookies.SetupCookie, cookieconstants.SetupGrantPath)
}
