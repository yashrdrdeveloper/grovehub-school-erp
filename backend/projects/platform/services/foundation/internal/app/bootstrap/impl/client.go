package impl

import (
	"context"
	"errors"
	"net/http"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/foundation/internal/app/accessor/infrastructure/impl"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	clientimpl "grovehub/services/foundation/internal/app/client/person/impl"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	"grovehub/services/foundation/internal/app/routes"
)

// The in-process client uses the same generated HTTP routes and controller
// validation pipeline as the external restricted routes; it does not open a TCP connection.
func newClient(controller restricted.PersonController) foundationclient.Client {
	internalMux := http.NewServeMux()
	for _, route := range routes.PlatformRoutes(controller) {
		internalMux.Handle(route.Method+" "+route.Pattern, route.Handler)
	}
	return clientimpl.NewPersonClient(internalMux)
}

func NewPersonClient(db *gorm.DB, events infrastructure.EventStore) (foundationclient.Client, error) {
	if utils.IsNull(db) || utils.IsNull(events) {
		return nil, errors.New(constants.PersonClientDependenciesMessage)
	}
	if db.Statement == nil || db.Statement.Context == nil {
		return nil, errors.New(constants.PersonClientDependenciesMessage)
	}
	parent := db.Statement.Context
	if err := parent.Err(); err != nil {
		return nil, err
	}
	schemaCtx, cancel := context.WithTimeout(parent, constants.SchemaCheckTimeout)
	defer cancel()
	repositories := newRepositories(db)
	if err := repositories.checkSchema(schemaCtx); err != nil {
		return nil, err
	}
	b := &composition{db: db, events: infrastructureimpl.NewEventStore(events)}
	services := newServices(repositories, b.newEvents())
	return newClient(newController(services)), nil
}
