package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) inspectProof(writer http.ResponseWriter, request *http.Request, prefix string, purpose string) {
	writer.Header().Set(cookies.HeaderCacheControl, cookies.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.EmptyRequest, dto.GrantResult]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
			result, err := controller.service.InspectProof(ctx, controller.cookies.Proof(request, prefix), purpose)
			if err != nil {
				return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (controller *Controller) RecoveryValidate(writer http.ResponseWriter, request *http.Request) {
	controller.inspectProof(writer, request, "Recovery", authconstants.RecoveryPurpose)
}

func (controller *Controller) InvitationValidate(writer http.ResponseWriter, request *http.Request) {
	controller.inspectProof(writer, request, "Invitation", authconstants.InvitationPurpose)
}
