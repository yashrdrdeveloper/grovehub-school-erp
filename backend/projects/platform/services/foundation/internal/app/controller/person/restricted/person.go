package restricted

import "net/http"

// @Routes /persons
// @Access RESTRICTED
// @Exposure INTERNAL
type PersonController interface {
	// @Capability foundation.persons.create
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)
	// @Capability foundation.persons.resolve
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /resolve
	Resolve(writer http.ResponseWriter, request *http.Request)
	// @Capability foundation.persons.get
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @GET /{gid}
	GetByGID(writer http.ResponseWriter, request *http.Request)
	// @Capability foundation.persons.update
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @PATCH /{gid}
	Update(writer http.ResponseWriter, request *http.Request)
	// @Capability foundation.persons.search
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
	// @Capability foundation.persons.deactivate
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @PATCH /{gid}/deactivate
	Deactivate(writer http.ResponseWriter, request *http.Request)
}
