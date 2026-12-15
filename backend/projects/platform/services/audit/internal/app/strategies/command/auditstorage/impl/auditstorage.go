package impl

import (
	"context"
	"io"

	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	dto "grovehub/services/audit/internal/app/dto/storage"
	"grovehub/services/audit/internal/app/strategies/command/auditstorage"
	"grovehub/services/audit/internal/app/strategies/command/auditstorage/helpers"
	shared "grovehub/services/audit/internal/app/strategies/command/helpers"
)

// @Strategy
type strategy struct {
	database command.Database[*gorm.DB]
	inspect  auditstorage.Inspector
}

func New(db command.Database[*gorm.DB]) command.Command {
	return NewWithInspector(db, helpers.Inspect)
}

func NewWithInspector(db command.Database[*gorm.DB], operation auditstorage.Inspector) command.Command {
	return &strategy{database: db, inspect: operation}
}

func (s *strategy) Run(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	return shared.RunJSON(ctx, args, output, diagnostics, "", helpers.Parse,
		func(ctx context.Context, options string) ([]dto.StorageTable, error) {
			return helpers.Execute(ctx, s.database, s.inspect, options)
		},
	)
}
