package impl

import (
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/audit/internal/app/accessor/identity"
	consumer "grovehub/services/audit/internal/app/events/consumers/activity"
	consumerimpl "grovehub/services/audit/internal/app/events/consumers/activity/impl"
	activity "grovehub/services/audit/internal/app/services/activity"
	activityimpl "grovehub/services/audit/internal/app/services/activity/impl"
)

type services struct {
	activity activity.Service
	consumer consumer.Consumer
}

func newServices(r repositories, access identity.Accessor, unit coredatabase.UnitOfWork) services {
	return services{
		activity: activityimpl.New(r.activity, access),
		consumer: consumerimpl.New(unit, r.activity, r.eventReceipt, r.rejection),
	}
}
