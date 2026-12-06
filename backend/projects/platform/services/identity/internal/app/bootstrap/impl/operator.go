package impl

import (
	"context"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
	foundationperson "grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	adminprovision "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision"
	"grovehub/services/identity/internal/app/strategies/command/bootstrapadmin"
	"grovehub/services/identity/internal/app/strategies/command/mailreconcile"
	"grovehub/services/identity/internal/app/strategies/command/rbacprovision"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error, personClientFactory ...func(*gorm.DB) (foundationperson.Client, error)) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: constants.ServiceName,
		RegisterCommands: func(db command.Database[*gorm.DB]) map[string]command.Command {
			bootstrapAdmin := bootstrapadmin.New()
			if len(personClientFactory) == 1 && personClientFactory[0] != nil {
				bootstrapAdmin = bootstrapadmin.NewWithFoundation(adminprovision.FoundationClientFactory(personClientFactory[0]))
			}
			return map[string]command.Command{
				constants.BootstrapAdminCommand: bootstrapAdmin,
				constants.MailReconcileCommand:  mailreconcile.New(db),
				constants.RBACProvisionCommand:  rbacprovision.New(),
			}
		},
		MigrationPlan: platformbootstrap.Migration[*gorm.DB]{
			Target: platformbootstrap.BusinessDatabase,
			Run:    migrate,
		},
	}
}
