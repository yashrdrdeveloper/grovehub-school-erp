package helpers

import (
	"context"
	"errors"
	"net/http"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	corerequest "grovehub/libs/core/request"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/controller/constants"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

var (
	invalidDefinition     = coreerrors.NewDefinition("IDENTITY_PROJECT_CATALOG_INVALID", "Invalid request", http.StatusBadRequest)
	unavailableDefinition = coreerrors.NewDefinition("IDENTITY_PROJECT_CATALOG_UNAVAILABLE", "Operation unavailable", http.StatusServiceUnavailable)
)

// Prepare preserves the private protocol's route and authorization checks
// before Core binds or decodes the request.
func Prepare(
	writer http.ResponseWriter,
	request *http.Request,
	path, capability string,
	validator projectcatalogvalidator.Validator,
	dependency any,
) (context.Context, string, bool) {
	writer.Header().Set(constants.CacheControl, constants.NoStore)
	if !validRequest(request, path) {
		writer.WriteHeader(http.StatusBadRequest)
		return nil, "", false
	}
	if utils.IsNull(validator) {
		writer.WriteHeader(http.StatusServiceUnavailable)
		return nil, "", false
	}
	owner, err := validator.OwnerFor(request.Context(), capability)
	if err != nil {
		writer.WriteHeader(http.StatusForbidden)
		return nil, "", false
	}
	if utils.IsNull(dependency) {
		writer.WriteHeader(http.StatusServiceUnavailable)
		return nil, "", false
	}
	return request.Context(), owner, true
}

// Run is the ProjectCatalog restricted adapter. It performs the trusted owner
// check before Core parses the bounded, strict JSON request.
func Run[Request corerequest.Contract, Response any](
	writer http.ResponseWriter,
	request *http.Request,
	path, capability string,
	validator projectcatalogvalidator.Validator,
	dependency any,
	rules func(string) coreannotation.ValidationRules[Request],
	service func(context.Context, Request) (Response, error),
) {
	ctx, owner, ok := Prepare(writer, request, path, capability, validator, dependency)
	if !ok {
		return
	}
	corepipeline.RunStruct(writer, request.WithContext(ctx), corepipeline.StructConfig[Request, Response]{
		Rules:              rules(owner),
		MaxBodyBytes:       constants.MaxCatalogBodyBytes,
		StrictQuery:        true,
		InvalidParams:      invalidDefinition,
		InvalidQuery:       invalidDefinition,
		InvalidRequestBody: invalidDefinition,
		Fallback:           unavailableDefinition,
		Writer: corepipeline.Writer[Response]{
			Success: func(writer http.ResponseWriter, _ *http.Request, result corepipeline.Result[Response]) error {
				status := result.StatusCode
				if status == 0 {
					status = http.StatusOK
				}
				return corehttp.WriteSuccess(writer, status, result.Data)
			},
			Error: func(writer http.ResponseWriter, _ *http.Request, failure corepipeline.Failure) error {
				writer.WriteHeader(failure.StatusCode)
				return nil
			},
		},
		Service: func(ctx context.Context, input Request) (corepipeline.Result[Response], error) {
			result, err := service(ctx, input)
			if err != nil {
				return corepipeline.Result[Response]{}, MapError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func validRequest(request *http.Request, path string) bool {
	return utils.IsEqual(request.Method, http.MethodPost) &&
		utils.IsEqual(request.URL.Path, path) &&
		utils.IsEmpty(request.URL.RawPath) &&
		utils.IsEmpty(request.URL.RawQuery) && !request.URL.ForceQuery
}

func Writer[T any]() corepipeline.Writer[T] {
	return corepipeline.Writer[T]{
		Success: func(writer http.ResponseWriter, _ *http.Request, result corepipeline.Result[T]) error {
			status := result.StatusCode
			if status == 0 {
				status = http.StatusOK
			}
			if status == http.StatusNoContent {
				writer.WriteHeader(status)
				return nil
			}
			return corehttp.WriteSuccess(writer, status, result.Data)
		},
		Error: func(writer http.ResponseWriter, _ *http.Request, failure corepipeline.Failure) error {
			writer.WriteHeader(failure.StatusCode)
			return nil
		},
	}
}

func MapError(err error) error {
	if err == nil {
		return nil
	}
	status := http.StatusServiceUnavailable
	switch {
	case errors.Is(err, scope.ErrDenied):
		status = http.StatusForbidden
	case errors.Is(err, projectcatalog.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, projectcatalog.ErrConflict):
		status = http.StatusConflict
	}
	definition := coreerrors.NewDefinition("IDENTITY_PROJECT_CATALOG", "Project catalog operation failed", status)
	return coreerrors.Wrap(definition, err)
}
