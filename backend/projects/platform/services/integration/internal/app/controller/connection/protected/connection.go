package protected

import "net/http"

// @Routes /connections
// @Access PROTECTED
// @Exposure EXTERNAL
type ConnectionController interface {
	// @Capability integration.create
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /
	Create(http.ResponseWriter, *http.Request)
	// @Capability integration.get
	// @TargetScope TENANT
	// @RequireActor true
	// @GET /{id}
	Get(http.ResponseWriter, *http.Request)
	// @Capability integration.list
	// @TargetScope TENANT
	// @RequireActor true
	// @GET /
	List(http.ResponseWriter, *http.Request)
	// @Capability integration.disconnect
	// @TargetScope TENANT
	// @RequireActor true
	// @DELETE /{id}
	Disconnect(http.ResponseWriter, *http.Request)
	// @Capability integration.oauth.start
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /{id}/oauth/start
	BeginOAuth(http.ResponseWriter, *http.Request)
	// @Capability integration.test
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /{id}/test
	RunTest(http.ResponseWriter, *http.Request)
	// @Capability integration.tests
	// @TargetScope TENANT
	// @RequireActor true
	// @GET /{id}/tests
	ListTests(http.ResponseWriter, *http.Request)
	// @Capability integration.watch
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /{id}/watch
	Watch(http.ResponseWriter, *http.Request)
	// @Capability integration.systemmail
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /system-mail/sender
	ConfigureSystemMailSender(http.ResponseWriter, *http.Request)
	// @Capability integration.action
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /{id}/actions/{action}
	ExecuteAction(http.ResponseWriter, *http.Request)
}
