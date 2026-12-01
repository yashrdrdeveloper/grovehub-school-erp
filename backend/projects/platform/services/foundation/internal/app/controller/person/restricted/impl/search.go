package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func (controller *PersonController) Search(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.SearchPersonsRequest, coresearch.Result[persondto.Person]]{
		Rules:              controller.validator.SearchRules(),
		InvalidRequestBody: personerror.InvalidPersonSearch,
		InvalidQuery:       personerror.InvalidPersonSearch,
		Fallback:           personerror.PersonSearchFailed,
		Service: func(ctx context.Context, input persondto.SearchPersonsRequest) (corepipeline.Result[coresearch.Result[persondto.Person]], error) {
			result, err := controller.service.Search(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}
