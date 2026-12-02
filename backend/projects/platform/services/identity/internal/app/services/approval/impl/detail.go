package impl

import (
	"context"
	"errors"

	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
)

func (service *ReadService) Detail(ctx context.Context, requestID string) (dto.Detail, error) {
	id, err := helpers.NormalizeID(requestID)
	if err != nil {
		return dto.Detail{}, err
	}
	var detail dto.Detail
	err = service.read(ctx, func(tx context.Context, scope repo.Visibility) error {
		request, err := service.reader.Get(tx, scope, id)
		if errors.Is(err, repo.ErrNotFound) {
			scope.Inbox = true
			request, err = service.reader.Get(tx, scope, id)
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
		detail = approvalmapper.ToDetail(request)
		return nil
	})
	if err != nil {
		return dto.Detail{}, err
	}
	return detail, nil
}
