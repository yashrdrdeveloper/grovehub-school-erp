package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func (controller *PersonController) Create(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.CreatePersonRequest, persondto.Person]{
		Rules:              controller.validator.CreateRules(),
		InvalidRequestBody: personerror.InvalidPersonRequest,
		InvalidQuery:       personerror.InvalidPersonRequest,
		Fallback:           personerror.PersonCreateFailed,
		Service: func(ctx context.Context, input persondto.CreatePersonRequest) (corepipeline.Result[persondto.Person], error) {
			person, created, err := controller.service.Create(ctx, input)
			return corepipeline.CreatedOrOK(person, created), err
		},
	})
}
