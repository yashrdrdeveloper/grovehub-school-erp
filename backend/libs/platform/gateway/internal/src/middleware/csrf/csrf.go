package csrf

import (
	"crypto/subtle"
	"net/http"

	"grovehub/libs/platform/gateway/internal/src/constants"
	"grovehub/libs/platform/session"
)

func Valid(request *http.Request) bool {
	if request == nil || len(request.Header.Values("X-CSRF-Token")) != 1 {
		return false
	}
	var cookieValue string
	cookies := 0
	for _, cookie := range request.Cookies() {
		if cookie.Name == session.CSRFName {
			cookies++
			cookieValue = cookie.Value
		}
	}
	value := request.Header.Values("X-CSRF-Token")[0]
	if cookies != 1 || cookieValue == "" || value == "" || len(value) > constants.MaxCSRFTokenLength || len(cookieValue) > constants.MaxCSRFTokenLength || len(value) != len(cookieValue) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(value), []byte(cookieValue)) == 1
}
