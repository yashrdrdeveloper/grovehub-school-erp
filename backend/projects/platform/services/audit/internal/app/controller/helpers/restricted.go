package helpers

import (
	"context"
	"net/http"
	"time"

	coreerrors "grovehub/libs/core/errors"
	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/request"
	"grovehub/libs/platform/authorization"
)

// RestrictedPolicy is selected by the resource controller, never by request data.
// It keeps transport limits, error definitions and authorization explicit.
type RestrictedPolicy struct {
	Route        authorization.RoutePolicy
	Timeout      time.Duration
	MaxBodyBytes int64
	Invalid      coreerrors.Definition
	Fallback     coreerrors.Definition
}

// RunRestricted authorizes the request before binding or decoding its DTO.
// The service remains responsible for authorization and business validation
// when called through any other trusted entrypoint.
func RunRestricted[Q request.Contract, R any](
	writer http.ResponseWriter,
	req *http.Request,
	verifier authorization.Verifier,
	policy RestrictedPolicy,
	config pipeline.StructConfig[Q, R],
) {
	ctx, cancel := context.WithTimeout(req.Context(), policy.Timeout)
	defer cancel()

	config.Decode = func(req *http.Request, destination any) error {
		req.Body = http.MaxBytesReader(writer, req.Body, policy.MaxBodyBytes)
		return corehttp.DecodeStrictJSON(req, destination)
	}
	config.StrictQuery = true
	config.InvalidRequestBody = policy.Invalid
	config.InvalidParams = policy.Invalid
	config.InvalidQuery = policy.Invalid
	config.Fallback = policy.Fallback

	handler := http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		pipeline.RunStruct(writer, req, config)
	})

	authorization.Protect(verifier, policy.Route, handler).ServeHTTP(writer, req.WithContext(ctx))
}
