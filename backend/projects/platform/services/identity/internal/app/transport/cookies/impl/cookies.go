// Package cookies owns HTTP cookie encoding only. Authentication, rate limits,
// Origin checks, and CSRF enforcement are implemented in Launcher gateway.
package impl

import (
	"net/http"
	"strings"

	"grovehub/libs/core/utils"

	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	cookies "grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
	"grovehub/services/identity/internal/app/transport/cookies/helpers"
)

type Manager struct{}

var _ cookies.Manager = (*Manager)(nil)

func New() cookies.Manager {
	return &Manager{}
}

func (*Manager) Issue(writer http.ResponseWriter, access string, refresh string, csrf string) {
	http.SetCookie(writer, &http.Cookie{
		Name:     cookies.AccessCookie,
		Value:    access,
		Path:     cookieconstants.SessionPath,
		MaxAge:   authconstants.AccessMaxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(writer, &http.Cookie{
		Name:     cookies.RefreshCookie,
		Value:    refresh,
		Path:     cookieconstants.RefreshPath,
		MaxAge:   authconstants.RefreshMaxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	if utils.IsNotEmpty(csrf) {
		helpers.WriteCSRF(writer, csrf, authconstants.RefreshMaxAge)
	}
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
}

func (*Manager) ClearSession(writer http.ResponseWriter) {
	paths := []struct {
		name string
		path string
	}{
		{cookies.AccessCookie, cookieconstants.SessionPath},
		{cookies.RefreshCookie, cookieconstants.RefreshPath},
		{cookies.CSRFName, cookieconstants.SessionPath},
	}
	for _, cookie := range paths {
		http.SetCookie(writer, &http.Cookie{
			Name:     cookie.name,
			Path:     cookie.path,
			MaxAge:   cookieconstants.ExpiredCookieMaxAge,
			Secure:   true,
			HttpOnly: utils.IsNotEqual(cookie.name, cookies.CSRFName),
			SameSite: http.SameSiteStrictMode,
		})
	}
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
}

func (*Manager) Read(request *http.Request, name string) string {
	cookie, err := request.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (*Manager) SetGrant(writer http.ResponseWriter, name string, path string, value string) {
	http.SetCookie(writer, &http.Cookie{
		Name:     name,
		Path:     path,
		Value:    value,
		MaxAge:   cookieconstants.GrantMaxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
}

func (m *Manager) ClearGrant(writer http.ResponseWriter, name string, path string) {
	http.SetCookie(writer, &http.Cookie{
		Name:     name,
		Path:     path,
		MaxAge:   cookieconstants.ExpiredCookieMaxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
}

func (*Manager) Proof(request *http.Request, prefix string) string {
	authorization := request.Header.Get(cookieconstants.HeaderAuthorization)
	if !strings.HasPrefix(authorization, prefix+cookieconstants.ProofSeparator) {
		return ""
	}
	return strings.TrimPrefix(authorization, prefix+cookieconstants.ProofSeparator)
}
