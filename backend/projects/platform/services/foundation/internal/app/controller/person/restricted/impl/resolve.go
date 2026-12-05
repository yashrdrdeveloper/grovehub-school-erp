package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func (controller *PersonController) Resolve(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.ResolvePersonRequest, persondto.Person]{
		Rules:              controller.validator.ResolveRules(),
		InvalidRequestBody: personerror.InvalidPersonRequest,
		InvalidQuery:       personerror.InvalidPersonRequest,
		Fallback:           personerror.PersonReadFailed,
		Service: func(ctx context.Context, input persondto.ResolvePersonRequest) (corepipeline.Result[persondto.Person], error) {
			person, err := controller.service.Resolve(ctx, input)
			return corepipeline.OK(person), err
		},
	})
}
