package impl

import (
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/audit/internal/app/accessor/identity"
	consumer "grovehub/services/audit/internal/app/events/consumers/activity"
	consumerimpl "grovehub/services/audit/internal/app/events/consumers/activity/impl"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/impl"
	processstrategy "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
	activity "grovehub/services/audit/internal/app/services/activity"
	activityimpl "grovehub/services/audit/internal/app/services/activity/impl"
	activityvalidator "grovehub/services/audit/internal/app/validators/activity/impl"
	eventvalidator "grovehub/services/audit/internal/app/validators/events/impl"
)

type services struct {
	activity activity.Service
	consumer consumer.Consumer
}

func newServices(r repositories, access identity.Accessor, unit coredatabase.UnitOfWork) services {
	mapper := activitymapper.NewActivityMapper()
	return services{
		activity: activityimpl.New(r.activity, access, activityvalidator.New(), mapper),
		consumer: consumerimpl.New(processimpl.New(processstrategy.New(unit, r.activity, r.eventReceipt, r.rejection, eventvalidator.New(), mapper))),
	}
}
