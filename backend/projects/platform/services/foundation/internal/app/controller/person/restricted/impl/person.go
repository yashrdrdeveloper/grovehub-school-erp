package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	capability "grovehub/services/foundation/internal/app/constants/authorization"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	foundationservices "grovehub/services/foundation/internal/app/services/person"
	foundationvalidators "grovehub/services/foundation/internal/app/validators/person"
)

type PersonController struct {
	service   foundationservices.PersonService
	validator foundationvalidators.PersonValidator
}

var _ restricted.PersonController = (*PersonController)(nil)

func NewPersonController(service foundationservices.PersonService, validator foundationvalidators.PersonValidator) restricted.PersonController {
	return &PersonController{service: service, validator: validator}
}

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

func (controller *PersonController) Deactivate(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.DeactivatePersonRequest, persondto.Person]{
		InvalidParams:      personerror.InvalidPersonGID,
		InvalidQuery:       personerror.InvalidPersonRequest,
		InvalidRequestBody: personerror.InvalidPersonRequest,
		Fallback:           personerror.PersonUpdateFailed,
		Service: func(ctx context.Context, input persondto.DeactivatePersonRequest) (corepipeline.Result[persondto.Person], error) {
			person, err := controller.service.Deactivate(ctx, input)
			return corepipeline.OK(person), err
		},
	})
}

func (controller *PersonController) GetByGID(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.GetPersonByGIDRequest, persondto.Person]{
		InvalidParams:      personerror.InvalidPersonGID,
		InvalidQuery:       personerror.InvalidPersonRequest,
		InvalidRequestBody: personerror.InvalidPersonRequest,
		Fallback:           personerror.PersonReadFailed,
		Service: func(ctx context.Context, input persondto.GetPersonByGIDRequest) (corepipeline.Result[persondto.Person], error) {
			person, err := controller.service.GetByGID(ctx, input)
			return corepipeline.OK(person), err
		},
	})
}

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

// Restrict is the external HTTP boundary for platform-global person records.
// The private in-process client intentionally uses a separate controller mux.
func Restrict(next restricted.PersonController) restricted.PersonController {
	return &restrictedController{next: next}
}

type restrictedController struct {
	next restricted.PersonController
}

var _ restricted.PersonController = (*restrictedController)(nil)

func (c *restrictedController) Create(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonCreate) {
		c.next.Create(w, r)
	}
}

func (c *restrictedController) Resolve(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonResolve) {
		c.next.Resolve(w, r)
	}
}

func (c *restrictedController) GetByGID(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonGet) {
		c.next.GetByGID(w, r)
	}
}

func (c *restrictedController) Update(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonUpdate) {
		c.next.Update(w, r)
	}
}

func (c *restrictedController) Search(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonSearch) {
		c.next.Search(w, r)
	}
}

func (c *restrictedController) Deactivate(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonDeactivate) {
		c.next.Deactivate(w, r)
	}
}

func (controller *PersonController) Search(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, corepipeline.StructConfig[persondto.SearchPersonsRequest, coresearch.Result[persondto.Person]]{
		InvalidRequestBody: personerror.InvalidPersonSearch,
		InvalidQuery:       personerror.InvalidPersonSearch,
		Fallback:           personerror.PersonSearchFailed,
		Service: func(ctx context.Context, input persondto.SearchPersonsRequest) (corepipeline.Result[coresearch.Result[persondto.Person]], error) {
			result, err := controller.service.Search(ctx, input)
			return corepipeline.OK(result), err
		},
	})
}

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
