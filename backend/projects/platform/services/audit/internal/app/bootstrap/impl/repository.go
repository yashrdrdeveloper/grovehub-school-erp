package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/contracts"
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

type restrictedRepositories struct {
	projectActivity projectactivity.Storage
	receipt         receipt.Storage
}

func newRestrictedRepositories(db *gorm.DB) restrictedRepositories {
	return restrictedRepositories{
		projectActivity: projectimpl.New(db),
		receipt:         receiptimpl.New(db),
	}
}

type repositories struct {
	activity  activity.Storage
	rejection rejection.Storage
	restrictedRepositories
}

func newRepositories(db *gorm.DB) repositories {
	return repositories{
		activity:               activityimpl.New(db),
		rejection:              rejectionimpl.New(db),
		restrictedRepositories: newRestrictedRepositories(db),
	}
}

func (r repositories) checkSchema() error {
	return helpers.CheckSchema(contracts.SchemaChecks{
		constants.ActivitySchema:        {Run: r.activity.Check, Definition: constants.ActivityMigrationRequired},
		constants.RejectionSchema:       {Run: r.rejection.Check, Definition: constants.RejectionMigrationRequired},
		constants.EventReceiptsSchema:   {Run: r.activity.CheckEventReceipts, Definition: constants.ReceiptMigrationRequired},
		constants.ProjectActivitySchema: {Run: r.projectActivity.Check, Definition: constants.ProjectActivityMigrationRequired},
		constants.MutationReceiptSchema: {Run: r.receipt.Check, Definition: constants.MutationReceiptMigrationRequired},
	})
}
