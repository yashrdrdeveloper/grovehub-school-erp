package impl

import (
	"context"
	"net/http"

	controller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/controller/identity/authentication/public"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/controller/identity/authentication/public/constants"
	identityservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/services/identity/authentication"
	coreerrors "grovehub/libs/core/errors"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	platformsession "grovehub/libs/platform/session"
	identityauth "grovehub/services/identity/client/authentication/dto"
)

type handler struct{ service identityservice.Service }

var _ controller.AuthenticationController = (*handler)(nil)

func New(service identityservice.Service) controller.AuthenticationController {
	return &handler{service: service}
}

func (h *handler) Login(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[identityauth.LoginRequest, identityauth.LoginData]{
		Decode: corehttp.DecodeStrictJSON, InvalidRequestBody: constants.InvalidRequest,
		InvalidQuery: constants.InvalidRequest, StrictQuery: true, MaxBodyBytes: 16 * 1024,
		Fallback: constants.LoginFailed,
		Service: func(ctx context.Context, input identityauth.LoginRequest) (corepipeline.Result[identityauth.LoginData], error) {
			grant, err := h.service.Login(ctx, input.RequestBody)
			if err != nil {
				return corepipeline.Result[identityauth.LoginData]{}, err
			}
			if grant.AccessToken == "" || grant.RefreshToken == "" || grant.CSRFToken == "" {
				return corepipeline.Result[identityauth.LoginData]{}, coreerrors.NewError(constants.LoginFailed)
			}
			writeSessionCookies(writer, grant)
			return corepipeline.OK(grant.Data), nil
		},
	})
}

func writeSessionCookies(writer http.ResponseWriter, grant identityauth.LoginGrant) {
	http.SetCookie(writer, &http.Cookie{Name: platformsession.AccessCookie, Value: grant.AccessToken, Path: "/", MaxAge: grant.Data.ExpiresIn, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.SetCookie(writer, &http.Cookie{Name: platformsession.RefreshCookie, Value: grant.RefreshToken, Path: constants.RefreshCookiePath, MaxAge: constants.RefreshCookieMaxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.SetCookie(writer, &http.Cookie{Name: platformsession.CSRFName, Value: grant.CSRFToken, Path: "/", MaxAge: constants.RefreshCookieMaxAge, Secure: true, SameSite: http.SameSiteLaxMode})
	writer.Header().Set(constants.CSRFHeader, grant.CSRFToken)
}
