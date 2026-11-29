package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/services/audit/internal/app/controller/operator/constants"
	"grovehub/services/audit/internal/app/controller/operator/helpers"
	restricted "grovehub/services/audit/internal/app/controller/operator/restricted"
	dto "grovehub/services/audit/internal/app/dto/operator"
	service "grovehub/services/audit/internal/app/services/operator"
	validator "grovehub/services/audit/internal/app/validators/operator"
)

type Controller struct {
	service service.Service
}

func New(service service.Service) restricted.OperatorController {
	return &Controller{service: service}
}

func (controller *Controller) Write(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, helpers.Policy{Subject: constants.WriterSubject, Scope: constants.Scope}, pipeline.StructConfig[dto.WriteRequest, pipeline.Empty]{
		Validate: validator.ValidateWrite,
		Service: func(ctx context.Context, input dto.WriteRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), controller.service.Store(ctx, input.RequestBody)
		},
	})
}



func (controller *Controller) Search(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, helpers.Policy{Subject: constants.ReaderSubject, Scope: constants.ReadScope}, pipeline.StructConfig[dto.SearchRequest, dto.SearchPage]{
		Validate: validator.ValidateSearch,
		Service: func(ctx context.Context, input dto.SearchRequest) (pipeline.Result[dto.SearchPage], error) {
			page, err := controller.service.Search(ctx, input.RequestBody)
			return pipeline.OK(page), err
		},
	})
}


