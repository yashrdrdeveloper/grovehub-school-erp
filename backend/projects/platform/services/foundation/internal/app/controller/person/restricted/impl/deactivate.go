package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func (controller *PersonController) Deactivate(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.DeactivatePersonRequest, persondto.Person]{
		InvalidParams: personerror.InvalidPersonGID,
		InvalidQuery:  personerror.InvalidPersonRequest,
		Fallback:      personerror.PersonUpdateFailed,
		Service: func(ctx context.Context, input persondto.DeactivatePersonRequest) (corepipeline.Result[persondto.Person], error) {
			person, err := controller.service.Deactivate(ctx, input)
			return corepipeline.OK(person), err
		},
	})
}
