package routes

import (
	"net/http"

	launchconstants "grovehub/launcher/internal/src/constants"
	"grovehub/launcher/internal/src/constants/errorcode"
	corehttp "grovehub/libs/core/http"
)

func RegisterFallback(mux *http.ServeMux) {
	mux.Handle(launchconstants.FallbackRoutePath, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_ = corehttp.WriteErrorContext(
			request.Context(),
			writer,
			http.StatusNotFound,
			errorcode.RouteNotFound,
		)
	}))
}
