package helpers

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/constants"
)

// ParamsConfig configures a path-bound endpoint with the standard Identity errors.
func ParamsConfig[Q, R any](service func(context.Context, Q) (corepipeline.Result[R], error)) corepipeline.StructConfig[Q, R] {
	return corepipeline.StructConfig[Q, R]{
		StrictQuery:        true,
		InvalidQuery:       definitions.InvalidRequest,
		InvalidParams:      definitions.InvalidRequest,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service:            service,
	}
}

// BodyConfig configures a strictly decoded JSON endpoint.
func BodyConfig[Q, R any](service func(context.Context, Q) (corepipeline.Result[R], error)) corepipeline.StructConfig[Q, R] {
	return corepipeline.StructConfig[Q, R]{
		Decode:             corehttp.DecodeStrictJSON,
		MaxBodyBytes:       constants.MaxJSONBodyBytes,
		StrictQuery:        true,
		InvalidQuery:       definitions.InvalidRequest,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service:            service,
	}
}

// ParamsBodyConfig combines path binding and strict JSON body validation.
func ParamsBodyConfig[Q, R any](service func(context.Context, Q) (corepipeline.Result[R], error)) corepipeline.StructConfig[Q, R] {
	config := BodyConfig[Q, R](service)
	config.InvalidParams = definitions.InvalidRequest
	return config
}

// EmptyConfig configures an endpoint without request parameters or body.
func EmptyConfig[Q, R any](service func(context.Context, Q) (corepipeline.Result[R], error)) corepipeline.StructConfig[Q, R] {
	return corepipeline.StructConfig[Q, R]{
		StrictQuery:        true,
		InvalidQuery:       definitions.InvalidRequest,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service:            service,
	}
}
