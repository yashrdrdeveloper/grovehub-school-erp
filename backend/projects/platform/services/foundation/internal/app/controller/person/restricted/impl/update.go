package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func (controller *PersonController) Update(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.UpdatePersonRequest, persondto.Person]{
		Rules:              controller.validator.UpdateRules(),
		InvalidParams:      personerror.InvalidPersonGID,
		InvalidRequestBody: personerror.InvalidPersonRequest,
		InvalidQuery:       personerror.InvalidPersonRequest,
		Fallback:           personerror.PersonUpdateFailed,
		Service: func(ctx context.Context, input persondto.UpdatePersonRequest) (corepipeline.Result[persondto.Person], error) {
			person, err := controller.service.Update(ctx, input)
			return corepipeline.OK(person), err
		},
	})
}
