package restricted

import "net/http"

// @Routes /
type OperatorController interface {
	// @POST /operator-activities
	Write(writer http.ResponseWriter, request *http.Request)
	// @POST /operator-activities/search
	Search(writer http.ResponseWriter, request *http.Request)
}
