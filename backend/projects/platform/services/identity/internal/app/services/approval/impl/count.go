package impl

import (
	"context"

	repo "grovehub/services/identity/internal/app/repository/approval"
)

func (service *ReadService) PendingCount(ctx context.Context) (int64, error) {
	var count int64
	err := service.read(ctx, func(tx context.Context, scope repo.Visibility) error {
		var err error
		count, err = service.reader.CountInbox(tx, scope)
		return err
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
