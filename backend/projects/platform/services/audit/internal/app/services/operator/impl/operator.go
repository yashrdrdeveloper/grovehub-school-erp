package impl

import (
	"context"
	"time"

	coreerrors "grovehub/libs/core/errors"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/operator"
	"grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/entity"
	repository "grovehub/services/audit/internal/app/repository/operator"
	"grovehub/services/audit/internal/app/services/operator"
	"grovehub/services/audit/internal/app/services/operator/helpers"
	validator "grovehub/services/audit/internal/app/validators/operator"
)

type service struct {
	repository repository.Repository
}

func New(repo repository.Repository) operator.Service {
	return &service{repository: repo}
}

func (s *service) Store(ctx context.Context, a producer.OperatorActivity) error {
	if !validator.ValidActivity(a) {
		return coreerrors.NewError(definitions.OperatorInvalid)
	}
	return helpers.StorageError(s.repository.InsertActivity(ctx, entity.OperatorActivity{
		EventID: a.EventID, ActorID: a.ActorID, ResourceID: a.ResourceID,
		Operation: a.Operation, OccurredAt: a.OccurredAt.UTC().Truncate(time.Microsecond), CorrelationID: a.CorrelationID,
	}))
}





func (s *service) Search(ctx context.Context, in dto.SearchInput) (dto.SearchPage, error) {
	if !validator.ValidSearch(in) {
		return dto.SearchPage{}, coreerrors.NewError(definitions.OperatorInvalid)
	}

	records, err := s.repository.SearchActivities(ctx, in.RowSize+1, (in.PageNumber-1)*in.RowSize)
	if err != nil {
		return dto.SearchPage{}, helpers.StorageError(err)
	}

	page := dto.SearchPage{Records: make([]producer.OperatorActivity, 0), PageNumber: in.PageNumber, RowSize: in.RowSize}
	if len(records) > in.RowSize {
		page.HasMore = true
		records = records[:in.RowSize]
	}

	for _, a := range records {
		page.Records = append(page.Records, producer.OperatorActivity{
			EventID: a.EventID, ActorID: a.ActorID, ResourceID: a.ResourceID,
			Operation: a.Operation, OccurredAt: a.OccurredAt, CorrelationID: a.CorrelationID,
		})
	}
	return page, nil
}

