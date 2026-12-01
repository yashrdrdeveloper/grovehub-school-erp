package producer

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/producer"
)

type Service interface {
	Produce(ctx context.Context, event dto.Event) error
	Record(ctx context.Context, activity dto.Activity) error
}
