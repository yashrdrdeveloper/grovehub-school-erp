package impl

import (
	"context"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	messagingmapper "grovehub/services/infrastructure/internal/app/mappers/messaging"
	messagingrepo "grovehub/services/infrastructure/internal/app/repository/messaging"
	"grovehub/services/infrastructure/internal/app/services/eventstore"
	enqueue "grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue"
	enqueueoperationimpl "grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/impl"
	enqueueimpl "grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/strategies/impl"
	messagingvalidator "grovehub/services/infrastructure/internal/app/validators/messaging"
)

type store struct{ enqueue.EnqueueOperation }

var _ eventstore.Store = (*store)(nil)

func New(repository messagingrepo.Repository, validator messagingvalidator.Validator, mapper messagingmapper.Mapper) eventstore.Store {
	return &store{EnqueueOperation: enqueueoperationimpl.New(enqueueimpl.New(repository, validator, mapper))}
}

func (store *store) Enqueue(ctx context.Context, event dto.Event) error {
	if utils.IsNull(store) || utils.IsNull(store.EnqueueOperation) {
		return errorcode.ErrInvalidStore
	}
	return store.EnqueueOperation.Enqueue(ctx, event)
}
