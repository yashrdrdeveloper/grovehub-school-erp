package restricted

import "net/http"

// @Routes /roles
// @Access RESTRICTED
// @Exposure INTERNAL
type RoleController interface {
	// @Capability identity.roles.create
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /
	CreateDraft(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.roles.update
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @PATCH /{roleId}
	UpdateMetadata(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.roles.search
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.roles.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /{roleId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.roles.permissions
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /{roleId}/permissions
	Permissions(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.roles.preview
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /{roleId}/permissions/preview
	PreviewPermissions(writer http.ResponseWriter, request *http.Request)
}
