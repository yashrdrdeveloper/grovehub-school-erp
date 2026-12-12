package impl

import (
	"context"
	"time"

	coreerrors "grovehub/libs/core/errors"
	coreid "grovehub/libs/core/id"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	servicehelpers "grovehub/services/foundation/internal/app/services/person/helpers"
	personflow "grovehub/services/foundation/internal/app/services/person/operations/create/flows"
	createhelpers "grovehub/services/foundation/internal/app/services/person/operations/create/helpers"
)

func (strategy *Creator) Persist(ctx context.Context, state *personflow.Create) corepipeline.Outcome[persondto.Person] {
	if utils.IsNull(strategy) || utils.IsNull(strategy.persons) || utils.IsNull(strategy.contacts) ||
		utils.IsNull(strategy.unitOfWork) || utils.IsNull(strategy.mapper) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerror.PersonCreateFailed))
	}
	gid, err := coreid.NewUUIDv7()
	return corepipeline.ResolveResult(gid, err,
		func(gid string) corepipeline.Outcome[persondto.Person] {
			strategy.buildPerson(state, gid)
			return strategy.persistPrepared(ctx, state)
		},
		createhelpers.FailCreate,
	)
}

func (strategy *Creator) buildPerson(state *personflow.Create, gid string) {
	person := createhelpers.NewPerson(gid, state.Request.RequestBody, time.Now().UTC())
	if utils.IsNotEmpty(state.IdempotencyKey) {
		person.IdempotencyKey = &state.IdempotencyKey
		person.RequestHash = &state.RequestHash
	}
	state.Contacts = servicehelpers.AssociateContacts(person, state.Contacts)
	person.SearchDetails = servicehelpers.BuildPersonSearchDetails(person, state.Contacts)
	state.Person = person
}

func (strategy *Creator) persistPrepared(ctx context.Context, state *personflow.Create) corepipeline.Outcome[persondto.Person] {
	result := corepipeline.Transactional(strategy.unitOfWork, strategy.persistWrites)(ctx, state)
	return corepipeline.Recover(ctx, state, result,
		corepipeline.OnError(repositoryerrors.ErrPersonIdempotencyKeyAlreadyExists, strategy.recoverIdempotency),
		corepipeline.OnError(repositoryerrors.ErrContactAlreadyExists, strategy.recoverContacts),
		corepipeline.OtherwiseError(strategy.failCreateWithGID),
	)
}

// @Transactional
func (strategy *Creator) persistWrites(ctx context.Context, state *personflow.Create) corepipeline.Outcome[persondto.Person] {
	next := strategy.mapper.ToPersonResponse(state.Person, state.Contacts)
	return corepipeline.Sequence(ctx, next, true,
		func(ctx context.Context) error { return strategy.persons.Create(ctx, state.Person) },
		func(ctx context.Context) error {
			return strategy.contacts.ReplaceForPerson(ctx, state.Person.GID, state.Contacts)
		},
		func(ctx context.Context) error {
			return strategy.events.Enqueue(ctx, foundationevents.Created, nil, &next)
		},
	)
}

func (strategy *Creator) recoverIdempotency(ctx context.Context, state *personflow.Create, _ error) corepipeline.Outcome[persondto.Person] {
	return corepipeline.RequireHandled(strategy.Idempotency(ctx, state), coreerrors.NewError(personerror.PersonReadFailed))
}

func (strategy *Creator) recoverContacts(ctx context.Context, state *personflow.Create, _ error) corepipeline.Outcome[persondto.Person] {
	return corepipeline.RequireHandled(strategy.Contacts(ctx, state), coreerrors.NewError(personerror.PersonCreateFailed))
}
