package impl

import (
	"context"
	"encoding/json"
	"net/http"

	launchconstants "grovehub/launcher/internal/src/constants"
	"grovehub/launcher/internal/src/services"
	"grovehub/launcher/internal/src/services/serviceConfiguration/constants"
	"grovehub/launcher/internal/src/services/serviceConfiguration/helpers"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
)

type serviceConfiguration struct {
	configurations []services.Configuration
	registry       authorization.Verifier
}

var (
	_ services.ServiceConfiguration = (*serviceConfiguration)(nil)
	_ coregateway.WorkloadVerifier  = (*serviceConfiguration)(nil)
)

func New(configurations []services.Configuration, registry authorization.Verifier) *serviceConfiguration {
	return &serviceConfiguration{
		configurations: helpers.CopyConfigurations(configurations),
		registry:       registry,
	}
}

func DefaultConfigurations() []services.Configuration {
	return []services.Configuration{
		{Name: constants.Registry},
		{Name: constants.Infrastructure},
		{Name: constants.Foundation, Dependencies: []string{constants.Infrastructure}},
		{Name: constants.Integration, Dependencies: []string{constants.Infrastructure, constants.Registry}},
		{Name: constants.Identity, Dependencies: []string{constants.Foundation, constants.Integration, constants.Infrastructure, constants.Registry}},
		{Name: constants.Audit, Dependencies: []string{constants.Infrastructure, constants.Identity, constants.Registry}},
	}
}

func (service *serviceConfiguration) GetAll() []services.Configuration {
	return helpers.CopyConfigurations(service.configurations)
}

func (service *serviceConfiguration) Routes() platformbootstrap.Routes {
	return platformbootstrap.Routes{{
		Service: constants.ServiceName, Method: http.MethodGet, Pattern: constants.RoutePath,
		Handler: service, Access: platformbootstrap.Restricted, Exposure: platformbootstrap.Internal,
		Policy: platformbootstrap.RoutePolicy{
			Capability: constants.Capability, TargetScope: constants.TargetScope,
			RequireWorkload: true,
		},
	}}
}

func (service *serviceConfiguration) VerifyWorkload(ctx context.Context, request *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil ||
		request.Pattern != constants.RoutePattern || request.Method != http.MethodGet ||
		request.URL.Path != constants.RoutePath || request.URL.RawPath != "" || request.URL.RawQuery != "" || request.URL.ForceQuery ||
		(request.Body != nil && request.Body != http.NoBody) || request.ContentLength != 0 || len(request.TransferEncoding) != 0 ||
		len(request.Header.Values(launchconstants.CookieHeader)) != 0 || len(request.Header.Values(launchconstants.IdentityProofHeader)) != 0 ||
		len(request.Header.Values(launchconstants.ProjectIDHeader)) != 0 {
		return nil, coregateway.ErrWorkloadDenied
	}
	verified, err := authorization.AuthorizeHTTP(ctx, request, service.registry, authorization.HTTPPolicy{
		Target: scope.Target{Level: scope.Platform}, Capability: constants.Capability,
	})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	return verified, nil
}

func (service *serviceConfiguration) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(launchconstants.ContentTypeHeader, launchconstants.JSONContentType)
	writer.Header().Set(launchconstants.CacheControlHeader, launchconstants.NoStoreCacheControl)
	writer.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(writer).Encode(service.GetAll())
}
