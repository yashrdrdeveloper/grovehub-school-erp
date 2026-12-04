package metadata

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/role"
)

type Operation interface {
	CreateDraft(ctx context.Context, request dto.CreateDraft) (dto.Detail, error)
	UpdateMetadata(ctx context.Context, roleID string, request dto.UpdateMetadata) (dto.Detail, error)
}
