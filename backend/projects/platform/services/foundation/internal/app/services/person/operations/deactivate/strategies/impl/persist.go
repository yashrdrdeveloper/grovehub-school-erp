package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/foundation/internal/app/constants/domain"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	personhelpers "grovehub/services/foundation/internal/app/services/person/helpers"
	deactivateflow "grovehub/services/foundation/internal/app/services/person/operations/deactivate/flows"
)

// @Transactional
func (strategy *Deactivator) Persist(ctx context.Context, state *deactivateflow.Deactivate) corepipeline.Outcome[persondto.Person] {
	if utils.IsNull(strategy) || utils.IsNull(strategy.persons) || utils.IsNull(strategy.contacts) ||
		utils.IsNull(strategy.unitOfWork) || utils.IsNull(strategy.mapper) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerror.PersonUpdateFailed))
	}
	err := strategy.unitOfWork.Run(ctx, func(txCtx context.Context) error {
		if err := strategy.persons.Update(txCtx, state.UpdatedPerson); err != nil {
			return err
		}
		old := strategy.mapper.ToPersonResponse(state.Person, state.Contacts)
		next := strategy.mapper.ToPersonResponse(state.UpdatedPerson, state.Contacts)
		return strategy.events.Enqueue(txCtx, foundationevents.Deactivated, &old, &next)
	})
	if err != nil {
		if errors.Is(err, repositoryerrors.ErrPersonVersionConflict) {
			latest, contacts, readErr := personhelpers.ReadPerson(ctx, state.GID, strategy.persons, strategy.contacts, strategy.mapper)
			if readErr != nil {
				return corepipeline.Fail[persondto.Person](readErr)
			}
			if utils.IsEqual(latest.Status, domainconstants.PersonStatusDeactivated) {
				return corepipeline.Return(strategy.mapper.ToPersonResponse(latest, contacts), false)
			}
		}
		return corepipeline.Fail[persondto.Person](personhelpers.MapUpdateError(state.GID, err, strategy.mapper))
	}
	return corepipeline.Return(strategy.mapper.ToPersonResponse(state.UpdatedPerson, state.Contacts), false)
}
