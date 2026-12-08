package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

func (controller *Controller) inspectProof(writer http.ResponseWriter, request *http.Request, prefix string, purpose string) {
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.GrantResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
		result, err := controller.service.InspectProof(ctx, controller.cookies.Proof(request, prefix), purpose)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(result), nil
	}))
}

func (controller *Controller) RecoveryValidate(writer http.ResponseWriter, request *http.Request) {
	controller.inspectProof(writer, request, constants.RecoveryProofPrefix, authconstants.RecoveryPurpose)
}

func (controller *Controller) InvitationValidate(writer http.ResponseWriter, request *http.Request) {
	controller.inspectProof(writer, request, constants.InvitationProofPrefix, authconstants.InvitationPurpose)
}
