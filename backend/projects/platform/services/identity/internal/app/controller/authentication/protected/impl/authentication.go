package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	protected "grovehub/services/identity/internal/app/controller/authentication/protected"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
)

func (controller *Controller) ChangePassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[authdto.ChangePasswordRequest, authdto.StatusResult](func(ctx context.Context, input authdto.ChangePasswordRequest) (corepipeline.Result[authdto.StatusResult], error) {
		if err := controller.service.ChangePassword(ctx, input.RequestBody.NewPassword); err != nil {
			return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearSession(writer)
		return corepipeline.OK(authdto.StatusResult{
			Status:          constants.PasswordChanged,
			SessionsRevoked: true,
		}), nil
	}))
}

func (controller *Controller) Logout(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.StatusResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.StatusResult], error) {
		if err := controller.service.Logout(ctx); err != nil {
			return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearSession(writer)
		return corepipeline.OK(authdto.StatusResult{Status: constants.LoggedOut}), nil
	}))
}

func (controller *Controller) LogoutAll(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.RevocationResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.RevocationResult], error) {
		count, err := controller.service.LogoutAll(ctx)
		if err != nil {
			return corepipeline.Result[authdto.RevocationResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearSession(writer)
		return corepipeline.OK(authdto.RevocationResult{
			Status:       constants.AllSessionsRevoked,
			RevokedCount: count,
		}), nil
	}))
}

type Controller struct {
	cookies cookies.Manager
	service auth.Service
}

var _ protected.AuthenticationController = (*Controller)(nil)

func New(service auth.Service, manager cookies.Manager) protected.AuthenticationController {
	return &Controller{service: service, cookies: manager}
}

func (controller *Controller) Me(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, accountdto.Account](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[accountdto.Account], error) {
		account, err := controller.service.Me(ctx)
		return corepipeline.OK(account), helpers.Map(err)
	}))
}

func (controller *Controller) Reauthenticate(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[authdto.ReauthenticateRequest, authdto.StatusResult](func(ctx context.Context, input authdto.ReauthenticateRequest) (corepipeline.Result[authdto.StatusResult], error) {
		if err := controller.service.Reauthenticate(ctx, input.RequestBody.Password); err != nil {
			return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(authdto.StatusResult{Status: constants.Reauthenticated}), nil
	}))
}

func (controller *Controller) RevokeSession(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[authdto.RevokeSessionRequest, authdto.SessionRevokedResult](func(ctx context.Context, input authdto.RevokeSessionRequest) (corepipeline.Result[authdto.SessionRevokedResult], error) {
		sessionID := input.Params.SessionID
		if err := controller.service.RevokeSession(ctx, sessionID); err != nil {
			return corepipeline.Result[authdto.SessionRevokedResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(authdto.SessionRevokedResult{
			SessionID: sessionID,
			Status:    constants.SessionRevoked,
		}), nil
	}))
}

func (controller *Controller) Sessions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.SessionsResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.SessionsResult], error) {
		result, err := controller.service.ListSessions(ctx)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
