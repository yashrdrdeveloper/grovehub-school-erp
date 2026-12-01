package migrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/pressly/goose/v3"

	"grovehub/libs/core/utils"
	resources "grovehub/services/identity/internal/resources"
	"grovehub/services/identity/internal/resources/migrations/constants"
)

// Migrate applies embedded forward migrations before runtime startup.
// Goose's global settings are not safe for concurrent migration runs.
func Migrate(ctx context.Context, db *sql.DB) error {
	if utils.IsNull(db) {
		return errors.New("identity migrations require a database")
	}
	if err := goose.SetDialect(constants.Dialect); err != nil {
		return fmt.Errorf("set Identity migration dialect: %w", err)
	}
	goose.SetBaseFS(resources.Migrations)
	defer goose.SetBaseFS(nil)
	goose.SetTableName(constants.StateTable)
	if err := goose.UpContext(ctx, db, constants.Directory); err != nil {
		return fmt.Errorf("apply Identity migrations: %w", err)
	}
	return nil
}
