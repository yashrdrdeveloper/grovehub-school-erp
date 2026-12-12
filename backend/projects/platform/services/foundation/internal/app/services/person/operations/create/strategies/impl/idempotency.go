package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	coreutils "grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	personflow "grovehub/services/foundation/internal/app/services/person/operations/create/flows"
	createhelpers "grovehub/services/foundation/internal/app/services/person/operations/create/helpers"
)

func (strategy *Creator) Idempotency(ctx context.Context, state *personflow.Create) corepipeline.Outcome[persondto.Person] {
	return corepipeline.Decide(ctx, state,
		corepipeline.When(
			func(state *personflow.Create) bool { return coreutils.IsEmpty(state.IdempotencyKey) },
			corepipeline.Continue[personflow.Create, persondto.Person],
		),
		corepipeline.Otherwise(strategy.readIdempotency),
	)
}

func (strategy *Creator) readIdempotency(ctx context.Context, state *personflow.Create) corepipeline.Outcome[persondto.Person] {
	if coreutils.IsNull(strategy) || coreutils.IsNull(strategy.persons) {
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerror.PersonReadFailed))
	}
	person, err := strategy.persons.FindByIdempotencyKey(ctx, state.IdempotencyKey)
	return corepipeline.Lookup(person, err, repositoryerrors.ErrPersonNotFound,
		func(person entity.Person) corepipeline.Outcome[persondto.Person] {
			return corepipeline.Decide(ctx, state,
				corepipeline.When(
					func(*personflow.Create) bool {
						return coreutils.IsNotEqual(coreutils.NullableString(person.RequestHash), state.RequestHash)
					},
					func(context.Context, *personflow.Create) corepipeline.Outcome[persondto.Person] {
						return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerror.PersonIdempotencyConflict))
					},
				),
				corepipeline.Otherwise(func(ctx context.Context, _ *personflow.Create) corepipeline.Outcome[persondto.Person] {
					return strategy.returnExisting(ctx, person)
				}),
			)
		},
		func() corepipeline.Outcome[persondto.Person] { return corepipeline.Next[persondto.Person]() },
		createhelpers.FailRead,
	)
}
