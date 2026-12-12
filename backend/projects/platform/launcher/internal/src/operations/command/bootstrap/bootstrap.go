package bootstrap

import (
	"fmt"
	"io"
	"log/slog"

	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/operations/command/bootstrap/constants"
	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
	databaseimpl "grovehub/launcher/internal/src/operations/command/database/impl"
	"grovehub/launcher/internal/src/operations/command/registry"
	registryimpl "grovehub/launcher/internal/src/operations/command/registry/impl"
	"grovehub/launcher/internal/src/strategies/migrate"
	"grovehub/launcher/internal/src/strategies/serve"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
	auditbootstrap "grovehub/services/audit/bootstrap"
	foundationbootstrap "grovehub/services/foundation/bootstrap"
	foundationperson "grovehub/services/foundation/client/person"
	identitybootstrap "grovehub/services/identity/bootstrap"
	infrastructurepublic "grovehub/services/infrastructure"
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
		identitybootstrap.OperatorWithClients(NewIdentityPersonClient, integrationbootstrap.NewOperatorMailClient),
		auditbootstrap.OperatorWithReplaySourceFactory(infrastructurepublic.NewReplaySource),
	})
}

// NewIdentityPersonClient composes Identity's operator-only Foundation client
// with the Infrastructure event store used by person mutations.
func NewIdentityPersonClient(db *gorm.DB) (foundationperson.Client, error) {
	return foundationbootstrap.NewOperatorPersonClient(db, infrastructurepublic.NewEventStore(db))
}

// NewWithServices preserves bootstrap order for migrations and rejects collisions.
func NewWithServices(db command.Database[*gorm.DB], server command.Command, services []platformbootstrap.Service[*gorm.DB]) (registry.Registry, error) {
	commands := map[string]command.Command{
		commandconstants.ServeCommandName:   server,
		commandconstants.MigrateCommandName: nil,
	}
	targets := make([]migrate.Target, 0, len(services))
	names := make(map[string]bool, len(services))

	for _, service := range services {
		name := service.Name()
		if name == "" || name == commandconstants.AllMigrationsTarget || names[name] {
			return nil, fmt.Errorf(bootstrapconstants.InvalidServiceBootstrapError, name)
		}
		names[name] = true
		migration := service.Migration()
		if migration.Run != nil {
			targets = append(targets, migrate.Target{Name: name, Migration: migration})
		}

		for name, strategy := range service.Commands(db) {
			if _, exists := commands[name]; name == "" || strategy == nil || exists {
				return nil, fmt.Errorf(bootstrapconstants.InvalidCommandError, name)
			}
			commands[name] = strategy
		}
	}

	commands[commandconstants.MigrateCommandName] = migrate.New(db, targets)
	return registryimpl.New(commands), nil
}

// Dispatch converts bootstrap failures into the CLI failure code.
func Dispatch(args []string, output, diagnostics io.Writer, build func() (registry.Registry, error)) int {
	app, err := build()
	if err != nil {
		_, _ = fmt.Fprintln(diagnostics, err)
		return commandconstants.ExitFailure
	}

	return app.Run(args, output, diagnostics)
}
