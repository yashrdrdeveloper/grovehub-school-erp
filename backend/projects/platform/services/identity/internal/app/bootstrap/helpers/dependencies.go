package helpers

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/foundation/client/person"
	identityintegration "grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/infrastructure/client/messaging"
)

func ValidateDependencies(db *gorm.DB, foundation person.Client, integration identityintegration.Accessor, events messaging.EventStore, lookup session.TenantStateLookup) error {
	switch {
	case utils.IsNull(db):
		return constants.ErrDatabaseRequired
	case utils.IsNull(db.Config), utils.IsNull(db.Statement):
		return constants.ErrDatabaseInvalid
	case utils.IsNull(foundation):
		return constants.ErrFoundationRequired
	case utils.IsNull(integration):
		return constants.ErrIntegrationRequired
	case utils.IsNull(events):
		return constants.ErrEventStoreRequired
	case utils.IsNull(lookup):
		return constants.ErrTenantStateRequired
	}
	return nil
}
