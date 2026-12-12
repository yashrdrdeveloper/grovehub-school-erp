package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	public "grovehub/services/identity/internal/app/controller/authentication/public"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
	cookiehelpers "grovehub/services/identity/internal/app/transport/cookies/helpers"
)

func (controller *Controller) ForgotPassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.ForgotPasswordRequest, dto.AcceptedResult](func(ctx context.Context, input dto.ForgotPasswordRequest) (corepipeline.Result[dto.AcceptedResult], error) {
		// A public recovery request must not reveal account eligibility.
		_ = controller.service.Forgot(ctx, input.RequestBody.Email)
		return corepipeline.Result[dto.AcceptedResult]{
			StatusCode: http.StatusAccepted,
			Data:       dto.AcceptedResult{Accepted: true, Delivery: constants.RecoveryDeliveryEmail},
		}, nil
	}))
}

func (controller *Controller) exchange(writer http.ResponseWriter, request *http.Request, prefix string, purpose string, cookie string, path string) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.GrantResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
		csrf, err := controller.newSecret(constants.CSRFSecretBytes)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		grant, err := controller.service.Exchange(ctx, controller.cookies.Proof(request, prefix), purpose)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		controller.cookies.SetGrant(writer, cookie, path, grant.Secret)
		cookiehelpers.WriteCSRF(writer, csrf, cookieconstants.GrantMaxAge)
		return corepipeline.OK(grant.Data), nil
	}))
}

func (controller *Controller) InvitationExchange(writer http.ResponseWriter, request *http.Request) {
	controller.exchange(writer, request, constants.InvitationProofPrefix, authconstants.InvitationPurpose, cookies.SetupCookie, cookieconstants.SetupGrantPath)
}

func (controller *Controller) InvitationValidate(writer http.ResponseWriter, request *http.Request) {
	controller.inspectProof(writer, request, constants.InvitationProofPrefix, authconstants.InvitationPurpose)
}

type Controller struct {
	cookies   cookies.Manager
	service   auth.Service
	newSecret func(int) (string, error)
}

var _ public.AuthenticationController = (*Controller)(nil)

func New(service auth.Service, manager cookies.Manager) public.AuthenticationController {
	return NewWithSecretGenerator(service, manager, secrets.NewSecret)
}

// NewWithSecretGenerator keeps credential preparation injectable for focused
// transport tests while production uses the cryptographic default.
func NewWithSecretGenerator(service auth.Service, manager cookies.Manager, newSecret func(int) (string, error)) public.AuthenticationController {
	if newSecret == nil {
		newSecret = secrets.NewSecret
	}
	return &Controller{service: service, cookies: manager, newSecret: newSecret}
}

func (controller *Controller) Login(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.LoginRequest, dto.LoginResult](func(ctx context.Context, input dto.LoginRequest) (corepipeline.Result[dto.LoginResult], error) {
		csrf, err := controller.newSecret(constants.CSRFSecretBytes)
		if err != nil {
			return corepipeline.Result[dto.LoginResult]{}, helpers.Map(err)
		}
		result, err := controller.service.Login(ctx, input.RequestBody, request.UserAgent())
		if err != nil {
			return corepipeline.Result[dto.LoginResult]{}, helpers.Map(err)
		}
		controller.cookies.Issue(writer, result.Cookies.Access, result.Cookies.Refresh, csrf)
		return corepipeline.OK(result.Data), nil
	}))
}

func (controller *Controller) inspectProof(writer http.ResponseWriter, request *http.Request, prefix string, purpose string) {
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.GrantResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
		result, err := controller.service.InspectProof(ctx, controller.cookies.Proof(request, prefix), purpose)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(result), nil
	}))
}

func (controller *Controller) RecoveryExchange(writer http.ResponseWriter, request *http.Request) {
	controller.exchange(writer, request, constants.RecoveryProofPrefix, authconstants.RecoveryPurpose, cookies.ResetCookie, cookieconstants.ResetGrantPath)
}

func (controller *Controller) RecoveryValidate(writer http.ResponseWriter, request *http.Request) {
	controller.inspectProof(writer, request, constants.RecoveryProofPrefix, authconstants.RecoveryPurpose)
}

func (controller *Controller) Refresh(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.RefreshResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.RefreshResult], error) {
		result, err := controller.service.Refresh(ctx, controller.cookies.Read(request, cookies.RefreshCookie))
		if err != nil {
			return corepipeline.Result[dto.RefreshResult]{}, helpers.Map(err)
		}
		controller.cookies.Issue(writer, result.Cookies.Access, result.Cookies.Refresh, "")
		return corepipeline.OK(result.Data), nil
	}))
}

func (controller *Controller) ResetGrantStatus(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.GrantResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
		result, err := controller.service.InspectProof(ctx, controller.cookies.Read(request, cookies.ResetCookie), authconstants.ResetGrantPurpose)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(result), nil
	}))
}

func (controller *Controller) ResetPassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.ResetPasswordRequest, dto.StatusResult](func(ctx context.Context, input dto.ResetPasswordRequest) (corepipeline.Result[dto.StatusResult], error) {
		if err := controller.service.ResetPassword(ctx, controller.cookies.Read(request, cookies.ResetCookie), input.RequestBody.NewPassword); err != nil {
			return corepipeline.Result[dto.StatusResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearGrant(writer, cookies.ResetCookie, cookieconstants.ResetGrantPath)
		return corepipeline.OK(dto.StatusResult{Status: constants.PasswordReset, SessionsRevoked: true}), nil
	}))
}
