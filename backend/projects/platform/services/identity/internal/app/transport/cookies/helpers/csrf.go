package helpers

import (
	"net/http"

	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

// WriteCSRF encodes the readable CSRF cookie for the supplied lifetime.
// Authentication and CSRF enforcement remain outside the transport layer.
func WriteCSRF(writer http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(writer, &http.Cookie{
		Name:     cookies.CSRFName,
		Value:    value,
		Path:     cookieconstants.SessionPath,
		MaxAge:   maxAge,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}
