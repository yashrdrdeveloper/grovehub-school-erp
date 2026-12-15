package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/contracts"
	"grovehub/services/audit/internal/app/bootstrap/helpers"
	activity "grovehub/services/audit/internal/app/repository/activity"
	activityimpl "grovehub/services/audit/internal/app/repository/activity/impl"
	eventreceipt "grovehub/services/audit/internal/app/repository/eventreceipt"
	eventreceiptimpl "grovehub/services/audit/internal/app/repository/eventreceipt/impl"
	receipt "grovehub/services/audit/internal/app/repository/mutationreceipt"
	receiptimpl "grovehub/services/audit/internal/app/repository/mutationreceipt/impl"
	projectactivity "grovehub/services/audit/internal/app/repository/projectactivity"
	projectimpl "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	rejection "grovehub/services/audit/internal/app/repository/rejectedevent"
	rejectionimpl "grovehub/services/audit/internal/app/repository/rejectedevent/impl"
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
	activity     activity.Storage
	eventReceipt eventreceipt.Repository
	rejection    rejection.Storage
	restrictedRepositories
}

func newRepositories(db *gorm.DB) repositories {
	return repositories{
		activity:               activityimpl.New(db),
		eventReceipt:           eventreceiptimpl.New(db),
		rejection:              rejectionimpl.New(db),
		restrictedRepositories: newRestrictedRepositories(db),
	}
}

func (r repositories) checkSchema(ctx context.Context) error {
	return helpers.CheckSchema(ctx, contracts.SchemaChecks{
		constants.ActivitySchema:        {Run: r.activity.Check, Definition: constants.ActivityMigrationRequired},
		constants.RejectionSchema:       {Run: r.rejection.Check, Definition: constants.RejectionMigrationRequired},
		constants.EventReceiptsSchema:   {Run: r.eventReceipt.Check, Definition: constants.ReceiptMigrationRequired},
		constants.ProjectActivitySchema: {Run: r.projectActivity.Check, Definition: constants.ProjectActivityMigrationRequired},
		constants.MutationReceiptSchema: {Run: r.receipt.Check, Definition: constants.MutationReceiptMigrationRequired},
	})
}
