package restricted

import "net/http"

// @Routes /connections
// @Access RESTRICTED
// @Exposure INTERNAL
type ConnectionController interface {
	// @Capability integration.oauth.callback
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @GET /oauth/{provider}/callback
	FinishOAuth(http.ResponseWriter, *http.Request)

	// @Capability integration.create
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /
	Create(http.ResponseWriter, *http.Request)
	// @Capability integration.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /{id}
	Get(http.ResponseWriter, *http.Request)
	// @Capability integration.list
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /
	List(http.ResponseWriter, *http.Request)
	// @Capability integration.disconnect
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @DELETE /{id}
	Disconnect(http.ResponseWriter, *http.Request)
	// @Capability integration.oauth.start
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /{id}/oauth/start
	BeginOAuth(http.ResponseWriter, *http.Request)
	// @Capability integration.test
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /{id}/test
	RunTest(http.ResponseWriter, *http.Request)
	// @Capability integration.tests
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /{id}/tests
	ListTests(http.ResponseWriter, *http.Request)
	// @Capability integration.watch
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /{id}/watch
	Watch(http.ResponseWriter, *http.Request)
	// @Capability integration.systemmail
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /system-mail/sender
	ConfigureSystemMailSender(http.ResponseWriter, *http.Request)
	// @Capability integration.action
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /{id}/actions/{action}
	ExecuteAction(http.ResponseWriter, *http.Request)
}
