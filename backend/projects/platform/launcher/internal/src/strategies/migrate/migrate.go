package migrate

import (
	"context"
	"fmt"
	"io"
	"strings"

	"gorm.io/gorm"

	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
	migrateconstants "grovehub/launcher/internal/src/strategies/migrate/constants"
	"grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
)

type Target struct {
	Name      string
	Migration bootstrap.Migration[*gorm.DB]
}

// @Strategy
type strategy struct {
	database command.Database[*gorm.DB]
	targets  []Target
}

func New(db command.Database[*gorm.DB], targets []Target) command.Command {
	return &strategy{database: db, targets: targets}
}

func (s *strategy) Run(parent context.Context, args []string, _ io.Writer, diagnostics io.Writer) int {
	if parent == nil || parent.Err() != nil {
		return commandconstants.ExitFailure
	}
	names := make([]string, 0, len(s.targets)+1)
	selected := make([]Target, 0, len(s.targets))
	for _, target := range s.targets {
		names = append(names, target.Name)
		if len(args) == 1 && (args[0] == commandconstants.AllMigrationsTarget || args[0] == target.Name) {
			selected = append(selected, target)
		}
	}

	if len(selected) == 0 {
		names = append(names, commandconstants.AllMigrationsTarget)
		_, _ = fmt.Fprintf(diagnostics, migrateconstants.UsageFormat, strings.Join(names, commandconstants.CommandNamesSeparator))
		return commandconstants.ExitUsage
	}

	ctx, cancel := context.WithTimeout(parent, migrateconstants.MigrationTimeout)
	defer cancel()

	var business *gorm.DB
	for _, target := range selected {
		if target.Migration.Target == bootstrap.AuditDatabase {
			if err := s.audit(ctx, business, target); err != nil {
				_, _ = fmt.Fprintln(diagnostics, err)
				return commandconstants.ExitFailure
			}
			continue
		}

		if business == nil {
			db, closeDB, err := s.database.Business(ctx)
			if err != nil {
				_, _ = fmt.Fprintf(diagnostics, migrateconstants.OpenMigrationDatabaseError, err)
				return commandconstants.ExitFailure
			}
			business = db
			defer closeDB()
		}

		if err := target.Migration.Run(ctx, business); err != nil {
			_, _ = fmt.Fprintf(diagnostics, migrateconstants.MigrateTargetErrorFormat, target.Name, err)
			return commandconstants.ExitFailure
		}
	}

	return commandconstants.ExitSuccess
}

func (s *strategy) audit(ctx context.Context, shared *gorm.DB, target Target) error {
	db, closeDB, err := s.database.Audit(ctx, shared)
	if err != nil {
		return fmt.Errorf(migrateconstants.OpenAuditDatabaseError, err)
	}
	defer closeDB()

	if err := target.Migration.Run(ctx, db); err != nil {
		return fmt.Errorf(migrateconstants.MigrateTargetError, target.Name, err)
	}

	return nil
}
