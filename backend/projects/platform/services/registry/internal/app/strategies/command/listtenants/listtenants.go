package listtenants

import (
	"context"
	"fmt"
	"io"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/command"
	"grovehub/services/registry/internal/app/repository/tenant/impl"
	"grovehub/services/registry/internal/app/strategies/command/listtenants/constants"
)

type strategy struct{ database command.Database[*gorm.DB] }

func New(database command.Database[*gorm.DB]) command.Command {
	return &strategy{database: database}
}

func (s *strategy) Run(parent context.Context, args []string, output, diagnostics io.Writer) int {
	if len(args) != 0 || utils.IsNull(s.database) || utils.IsNull(parent) {
		fmt.Fprintln(diagnostics, constants.DatabaseProviderRequired)
		return 1
	}
	ctx, cancel := context.WithTimeout(parent, constants.ContextTimeout)
	defer cancel()
	db, closeDB, err := s.database.Business(ctx)
	if err != nil {
		fmt.Fprintln(diagnostics, constants.OpenDatabaseFailure)
		return 1
	}
	if closeDB != nil {
		defer closeDB()
	}
	rows, err := impl.NewTenantRepository(db).ListAll(ctx)
	if err != nil {
		fmt.Fprintln(diagnostics, constants.ListTenantsFailure, err)
		return 1
	}
	for _, row := range rows {
		fmt.Fprintf(output, constants.TenantOutputFormat, row.TenantID, row.ProjectID, row.ExternalReference, row.Status)
	}
	return 0
}
