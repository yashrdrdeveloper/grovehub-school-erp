package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func (controller *PersonController) GetByGID(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.GetPersonByGIDRequest, persondto.Person]{
		InvalidParams: personerror.InvalidPersonGID,
		InvalidQuery:  personerror.InvalidPersonRequest,
		Fallback:      personerror.PersonReadFailed,
		Service: func(ctx context.Context, input persondto.GetPersonByGIDRequest) (corepipeline.Result[persondto.Person], error) {
			person, err := controller.service.GetByGID(ctx, input)
			return corepipeline.OK(person), err
		},
	})
}
