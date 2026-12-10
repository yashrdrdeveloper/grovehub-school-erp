package impl

import (
	"context"

	"grovehub/libs/core/utils"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/count"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/visibility"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Operation struct {
	reader     repo.Reader
	visibility visibility.Runner
}

var _ count.Operation = (*Operation)(nil)

func New(reader repo.Reader, runner visibility.Runner) count.Operation {
	return &Operation{reader: reader, visibility: runner}
}

func (operation *Operation) Execute(ctx context.Context) (int64, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.reader) || utils.IsNull(operation.visibility) {
		return 0, authorization.ErrUnavailable
	}

	var count int64
	err := operation.visibility.Run(ctx, func(tx context.Context, scope repo.Visibility) error {
		var err error
		count, err = operation.reader.CountInbox(tx, scope)
		return err
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
