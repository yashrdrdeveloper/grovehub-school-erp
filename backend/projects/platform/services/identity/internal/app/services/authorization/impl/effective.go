package impl

import (
	"context"
	"slices"

	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
)

func (service *Service) Effective(ctx context.Context) ([]permission.Code, error) {
	snapshot, err := service.load(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]permission.Code, 0)
	for code := range snapshot.Permissions {
		if evaluate.Allowed(ctx, code, snapshot) {
			result = append(result, code)
		}
	}
	slices.Sort(result)
	return result, nil
}
