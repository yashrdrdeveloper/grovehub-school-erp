package helpers

import (
	"net/http"

	"grovehub/libs/core/utils"
)

func Registration[T any](mux *http.ServeMux, controller T, register func(*http.ServeMux, T)) func() {
	if utils.IsNull(controller) {
		return nil
	}

	return func() {
		register(mux, controller)
	}
}
