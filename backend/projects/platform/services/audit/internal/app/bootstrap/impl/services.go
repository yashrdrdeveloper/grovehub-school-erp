package impl

import (
	"grovehub/libs/platform/session"
	consumer "grovehub/services/audit/internal/app/events/consumers/activity"
	consumerimpl "grovehub/services/audit/internal/app/events/consumers/activity/impl"
	activity "grovehub/services/audit/internal/app/services/activity"
	activityimpl "grovehub/services/audit/internal/app/services/activity/impl"
)

type services struct {
	activity activity.Service
	consumer consumer.Consumer
}

func newServices(r repositories, access session.ProtectedRouteAuthorizer) services {
	return services{
		activity: activityimpl.New(r.activity, access),
		consumer: consumerimpl.New(r.activity, r.rejection),
	}
}
