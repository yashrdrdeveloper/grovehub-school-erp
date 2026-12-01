package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/bootstrap/helpers"
	activity "grovehub/services/audit/internal/app/repository/activity"
	activityimpl "grovehub/services/audit/internal/app/repository/activity/impl"
	projectactivity "grovehub/services/audit/internal/app/repository/projectactivity"
	projectimpl "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	receipt "grovehub/services/audit/internal/app/repository/receipt"
	receiptimpl "grovehub/services/audit/internal/app/repository/receipt/impl"
	rejection "grovehub/services/audit/internal/app/repository/rejection"
	rejectionimpl "grovehub/services/audit/internal/app/repository/rejection/impl"
)

type repositories struct {
	activity        activity.Storage
	rejection       rejection.Storage
	projectActivity projectactivity.Storage
	receipt         receipt.Storage
}

func newRepositories(db *gorm.DB) repositories {
	return repositories{
		activity:        activityimpl.New(db),
		rejection:       rejectionimpl.New(db),
		projectActivity: projectimpl.New(db),
		receipt:         receiptimpl.New(db),
	}
}

func (r repositories) checkSchema() error {
	return helpers.CheckSchema(helpers.SchemaChecks{
		Activity:        r.activity.Check,
		Rejection:       r.rejection.Check,
		EventReceipts:   r.activity.CheckEventReceipts,
		ProjectActivity: r.projectActivity.Check,
		MutationReceipt: r.receipt.Check,
	})
}
