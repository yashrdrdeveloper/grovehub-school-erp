package impl

import (
	"context"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	messagingmapper "grovehub/services/infrastructure/internal/app/mappers/messaging"
	messagingrepo "grovehub/services/infrastructure/internal/app/repository/messaging"
	"grovehub/services/infrastructure/internal/app/services/eventstore"
	"grovehub/services/infrastructure/internal/app/services/eventstore/helpers"
	messagingvalidator "grovehub/services/infrastructure/internal/app/validators/messaging"
)

type store struct {
	repository messagingrepo.Repository
	validator  messagingvalidator.Validator
	mapper     messagingmapper.Mapper
}

var _ eventstore.Store = (*store)(nil)

func New(repository messagingrepo.Repository, validator messagingvalidator.Validator, mapper messagingmapper.Mapper) eventstore.Store {
	return &store{repository: repository, validator: validator, mapper: mapper}
}

func (store *store) Enqueue(ctx context.Context, event dto.Event) error {
	if utils.IsNull(ctx) || utils.IsNull(store) || utils.IsNull(store.repository) || utils.IsNull(store.validator) || utils.IsNull(store.mapper) {
		return errorcode.ErrInvalidStore
	}
	validated, err := coreannotation.Process(event, store.validator.EventRules())
	if err != nil {
		return err
	}
	bound, err := helpers.BindExecution(ctx, validated)
	if err != nil {
		return err
	}
	entry, err := store.mapper.ToEntity(bound, time.Now().UTC())
	if err != nil {
		return err
	}
	return store.repository.Enqueue(ctx, entry)
}
