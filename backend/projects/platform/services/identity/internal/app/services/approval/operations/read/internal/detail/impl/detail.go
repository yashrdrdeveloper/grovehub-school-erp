package impl

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/detail"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/visibility"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Operation struct {
	reader     repo.Reader
	visibility visibility.Runner
	mapper     approvalmapper.Mapper
}

var _ detail.Operation = (*Operation)(nil)

func New(reader repo.Reader, runner visibility.Runner, mapper approvalmapper.Mapper) detail.Operation {
	return &Operation{reader: reader, visibility: runner, mapper: mapper}
}

func (operation *Operation) Execute(ctx context.Context, requestID string) (dto.Detail, error) {
	id, err := helpers.NormalizeID(requestID)
	if err != nil {
		return dto.Detail{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.reader) || utils.IsNull(operation.visibility) || utils.IsNull(operation.mapper) {
		return dto.Detail{}, authorization.ErrUnavailable
	}

	var detail dto.Detail
	err = operation.visibility.Run(ctx, func(tx context.Context, scope repo.Visibility) error {
		request, err := operation.reader.Get(tx, scope, id)
		if errors.Is(err, repo.ErrNotFound) {
			scope.Inbox = true
			request, err = operation.reader.Get(tx, scope, id)
		}
		if err != nil {
			return err
		}
		if err := helpers.VerifyIntent(request); err != nil {
			return err
		}
		if scope.Inbox {
			if err := helpers.ReviewerIndependent(request, scope.AccountID); err != nil {
				return repo.ErrNotFound
			}
		}
		detail = operation.mapper.ToDetail(request)
		return nil
	})
	if err != nil {
		return dto.Detail{}, err
	}
	return detail, nil
}
