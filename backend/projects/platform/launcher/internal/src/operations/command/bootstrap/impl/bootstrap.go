package impl

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"gorm.io/gorm"

	platformruntime "grovehub/launcher/internal/src/bootstrap/impl"
	bootstrapconstants "grovehub/launcher/internal/src/operations/command/bootstrap/constants"
	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
	databaseimpl "grovehub/launcher/internal/src/operations/command/database/impl"
	"grovehub/launcher/internal/src/operations/command/registry"
	registryimpl "grovehub/launcher/internal/src/operations/command/registry/impl"
	"grovehub/launcher/internal/src/strategies/migrate"
	"grovehub/launcher/internal/src/strategies/serve"
	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
	auditbootstrap "grovehub/services/audit/bootstrap"
	foundationbootstrap "grovehub/services/foundation/bootstrap"
	foundationperson "grovehub/services/foundation/client/person"
	identitybootstrap "grovehub/services/identity/bootstrap"
	infrastructurebootstrap "grovehub/services/infrastructure/bootstrap"
	integrationbootstrap "grovehub/services/integration/bootstrap"
	registrybootstrap "grovehub/services/registry/bootstrap"
)

// New composes service bootstraps without initializing their HTTP runtimes.
func New(run func(*slog.Logger) error) (registry.Registry, error) {
	return NewWithServices(databaseimpl.New(), serve.New(run), []platformbootstrap.Service[*gorm.DB]{
		registrybootstrap.Operator(),
		foundationbootstrap.Operator(),
		infrastructurebootstrap.Operator(),
		integrationbootstrap.Operator(),
		identitybootstrap.OperatorWithClients(NewIdentityFoundationClient, integrationbootstrap.NewOperatorMailClient),
		auditbootstrap.OperatorWithReplaySourceFactory(infrastructurebootstrap.NewReplaySource),
	})
}

// NewIdentityFoundationClient composes Identity's Foundation client with the
// Infrastructure event store used by person mutations.
func NewIdentityFoundationClient(ctx context.Context) (foundationperson.Client, func(), error) {
	db, err := platformruntime.NewServicePostgresDB(ctx, "foundation")
	if err != nil {
		return nil, nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = sqlDB.Close() }
	client, err := foundationbootstrap.NewPersonClient(db, infrastructurebootstrap.NewEventStore(db))
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return client, cleanup, nil
}

// NewWithServices preserves bootstrap order for migrations and rejects collisions.
func NewWithServices(db command.Database[*gorm.DB], server command.Command, services []platformbootstrap.Service[*gorm.DB]) (registry.Registry, error) {
	if utils.IsNull(db) {
		return nil, fmt.Errorf(bootstrapconstants.InvalidCommandError, "database")
	}
	if utils.IsNull(server) {
		return nil, fmt.Errorf(bootstrapconstants.InvalidCommandError, commandconstants.ServeCommandName)
	}
	commands := map[string]command.Command{
		commandconstants.ServeCommandName:   server,
		commandconstants.MigrateCommandName: nil,
	}
	targets := make([]migrate.Target, 0, len(services))
	names := make(map[string]bool, len(services))

	for _, service := range services {
		if utils.IsNull(service) {
			return nil, fmt.Errorf(bootstrapconstants.InvalidServiceBootstrapError, "<nil>")
		}
		name := service.Name()
		if name == "" || name == commandconstants.AllMigrationsTarget || names[name] {
			return nil, fmt.Errorf(bootstrapconstants.InvalidServiceBootstrapError, name)
		}
		names[name] = true
		migration := service.Migration()
		if migration.Run != nil {
			if migration.Target != platformbootstrap.BusinessDatabase && migration.Target != platformbootstrap.AuditDatabase {
				return nil, fmt.Errorf(bootstrapconstants.InvalidServiceBootstrapError, name)
			}
			targets = append(targets, migrate.Target{Name: name, Migration: migration})
		}

		for name, strategy := range service.Commands(db) {
			if _, exists := commands[name]; name == "" || utils.IsNull(strategy) || exists {
				return nil, fmt.Errorf(bootstrapconstants.InvalidCommandError, name)
			}
			commands[name] = strategy
		}
	}

	commands[commandconstants.MigrateCommandName] = migrate.New(db, targets)
	return registryimpl.New(commands), nil
}

// Dispatch converts bootstrap failures into the CLI failure code.
func Dispatch(ctx context.Context, args []string, output, diagnostics io.Writer, build func() (registry.Registry, error)) int {
	if ctx == nil || build == nil {
		return commandconstants.ExitFailure
	}
	app, err := build()
	if err != nil || utils.IsNull(app) {
		if err == nil {
			err = fmt.Errorf(bootstrapconstants.InvalidCommandError, "registry")
		}
		_, _ = fmt.Fprintln(diagnostics, err)
		return commandconstants.ExitFailure
	}

	return app.Run(ctx, args, output, diagnostics)
}
