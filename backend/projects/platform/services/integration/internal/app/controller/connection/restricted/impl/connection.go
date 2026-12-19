package impl

import (
	"context"
	"net/http"
	"strings"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	clientprincipal "grovehub/services/integration/client/principal"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	connectionrestricted "grovehub/services/integration/internal/app/controller/connection/restricted"
	connectionconstants "grovehub/services/integration/internal/app/controller/connection/restricted/constants"
	connectionhelpers "grovehub/services/integration/internal/app/controller/connection/restricted/helpers"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
)

type Controller struct {
	service connectionservice.ConnectionService
}

var _ connectionrestricted.ConnectionController = (*Controller)(nil)

func New(service connectionservice.ConnectionService) connectionrestricted.ConnectionController {
	return &Controller{service: service}
}

func (c *Controller) FinishOAuth(writer http.ResponseWriter, request *http.Request) {
	controllerhelpers.RunStruct(writer, request, corepipeline.StructConfig[connectiondto.FinishOAuthRequest, connectiondto.OAuthCompletion]{
		Rules: coreannotation.ValidationRules[connectiondto.FinishOAuthRequest]{
			Normalize: func(input connectiondto.FinishOAuthRequest) (connectiondto.FinishOAuthRequest, error) {
				input.Params.Provider = strings.ToUpper(input.Params.Provider)
				return input, nil
			},
		},
		Service: func(ctx context.Context, input connectiondto.FinishOAuthRequest) (corepipeline.Result[connectiondto.OAuthCompletion], error) {
			result, err := c.service.FinishOAuth(ctx, input.Params.Provider, input.Query.Code, input.Query.State)
			if err != nil {
				return corepipeline.Result[connectiondto.OAuthCompletion]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) BeginOAuth(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.BeginOAuthRequest, connectiondto.OAuthStart]{
		Service: func(ctx context.Context, input connectiondto.BeginOAuthRequest) (corepipeline.Result[connectiondto.OAuthStart], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.BeginOAuth(ctx, principal.TenantID, input.Params.ID)
			if err != nil {
				return corepipeline.Result[connectiondto.OAuthStart]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) ConfigureSystemMailSender(writer http.ResponseWriter, request *http.Request) {
	request, ok := connectionhelpers.WithPrincipal(writer, request)
	if !ok || !connectionhelpers.RequireAdministrator(writer, request) {
		return
	}
	controllerhelpers.RunStruct(writer, request, corepipeline.StructConfig[
		connectiondto.ConfigureSystemMailSenderRequest,
		connectiondto.ConfigureSystemMailSenderResponse,
	]{
		MaxBodyBytes: connectionconstants.JSONRequestBodyMaxBytes,
		Service: func(ctx context.Context, input connectiondto.ConfigureSystemMailSenderRequest) (corepipeline.Result[connectiondto.ConfigureSystemMailSenderResponse], error) {
			principal, _ := clientprincipal.From(ctx)
			if err := c.service.ConfigureSystemMailSender(ctx, principal.TenantID, input.RequestBody.ConnectionID); err != nil {
				return corepipeline.Result[connectiondto.ConfigureSystemMailSenderResponse]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(connectiondto.ConfigureSystemMailSenderResponse{ConnectionID: input.RequestBody.ConnectionID}), nil
		},
	})
}

func (c *Controller) Create(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.CreateEndpointRequest, connectiondto.Connection]{
		MaxBodyBytes: connectionconstants.JSONRequestBodyMaxBytes,
		Service: func(ctx context.Context, input connectiondto.CreateEndpointRequest) (corepipeline.Result[connectiondto.Connection], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.Create(ctx, principal.TenantID, input.RequestBody)
			if err != nil {
				return corepipeline.Result[connectiondto.Connection]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.Created(result), nil
		},
	})
}

func (c *Controller) Disconnect(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.DisconnectRequest, connectiondto.Connection]{
		Service: func(ctx context.Context, input connectiondto.DisconnectRequest) (corepipeline.Result[connectiondto.Connection], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.Disconnect(ctx, principal.TenantID, input.Params.ID)
			if err != nil {
				return corepipeline.Result[connectiondto.Connection]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) ExecuteAction(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.ExecuteActionRequest, any]{
		MaxBodyBytes: connectionconstants.ActionBodyMaxBytes,
		Service: func(ctx context.Context, input connectiondto.ExecuteActionRequest) (corepipeline.Result[any], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.ExecuteAction(ctx, principal.TenantID, input.Params.ID, providerdto.Action(input.Params.Action), input.RequestBody.Input)
			if err != nil {
				return corepipeline.Result[any]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.GetRequest, connectiondto.Connection]{
		Service: func(ctx context.Context, input connectiondto.GetRequest) (corepipeline.Result[connectiondto.Connection], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.Get(ctx, principal.TenantID, input.Params.ID)
			if err != nil {
				return corepipeline.Result[connectiondto.Connection]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) List(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.ListRequest, []connectiondto.Connection]{
		Service: func(ctx context.Context, _ connectiondto.ListRequest) (corepipeline.Result[[]connectiondto.Connection], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.List(ctx, principal.TenantID, principal.ActorGID)
			if err != nil {
				return corepipeline.Result[[]connectiondto.Connection]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) ListTests(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.ListTestsRequest, []connectiondto.ConnectionTest]{
		Service: func(ctx context.Context, input connectiondto.ListTestsRequest) (corepipeline.Result[[]connectiondto.ConnectionTest], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.ListTests(ctx, principal.TenantID, input.Params.ID)
			if err != nil {
				return corepipeline.Result[[]connectiondto.ConnectionTest]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) RunTest(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.RunTestRequest, connectiondto.ConnectionTest]{
		MaxBodyBytes: connectionconstants.JSONRequestBodyMaxBytes,
		Service: func(ctx context.Context, input connectiondto.RunTestRequest) (corepipeline.Result[connectiondto.ConnectionTest], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.RunTest(ctx, principal.TenantID, input.Params.ID, input.RequestBody.Direction)
			if err != nil {
				return corepipeline.Result[connectiondto.ConnectionTest]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (c *Controller) Watch(writer http.ResponseWriter, request *http.Request) {
	connectionhelpers.Run(writer, request, corepipeline.StructConfig[connectiondto.WatchRequest, connectiondto.Watch]{
		Service: func(ctx context.Context, input connectiondto.WatchRequest) (corepipeline.Result[connectiondto.Watch], error) {
			principal, _ := clientprincipal.From(ctx)
			result, err := c.service.Watch(ctx, principal.TenantID, input.Params.ID)
			if err != nil {
				return corepipeline.Result[connectiondto.Watch]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}
