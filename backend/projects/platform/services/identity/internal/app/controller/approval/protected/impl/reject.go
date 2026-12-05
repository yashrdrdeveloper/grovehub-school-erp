package impl

import (
	"net/http"

	kind "grovehub/services/identity/internal/app/constants/approval"
)

func (controller *Controller) Reject(writer http.ResponseWriter, request *http.Request) {
	controller.decide(writer, request, kind.Reject)
}
