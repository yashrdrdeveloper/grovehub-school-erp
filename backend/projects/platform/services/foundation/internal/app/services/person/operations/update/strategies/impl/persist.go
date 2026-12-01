package impl

import (
	"context"
	"errors"

	corepipeline "grovehub/libs/core/pipeline"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	personhelpers "grovehub/services/foundation/internal/app/services/person/helpers"
	updateflow "grovehub/services/foundation/internal/app/services/person/operations/update/flows"
	updatehelpers "grovehub/services/foundation/internal/app/services/person/operations/update/helpers"
)

// @Transactional
func (strategy *Updater) Persist(ctx context.Context, state *updateflow.Update) corepipeline.Outcome[persondto.Person] {
	err := strategy.unitOfWork.Run(ctx, func(txCtx context.Context) error {
		if err := strategy.persons.Update(txCtx, state.UpdatedPerson); err != nil {
			return err
		}
		if state.ContactsChanged {
			if err := strategy.contacts.ReplaceForPerson(txCtx, state.UpdatedPerson.GID, state.UpdatedContacts); err != nil {
				return err
			}
		}
		old := strategy.mapper.ToPersonResponse(state.Person, state.Contacts)
		next := strategy.mapper.ToPersonResponse(state.UpdatedPerson, state.UpdatedContacts)
		return strategy.events.Enqueue(txCtx, foundationevents.Updated, &old, &next)
	})
	if err != nil {
		if errors.Is(err, repositoryerrors.ErrPersonVersionConflict) {
			latest, latestContacts, readErr := personhelpers.ReadPerson(ctx, state.GID, strategy.persons, strategy.contacts, strategy.mapper)
			if readErr != nil {
				return corepipeline.Fail[persondto.Person](readErr)
			}
			_, _, stillChanged, reconcileErr := updatehelpers.ApplyPersonUpdate(ctx, latest, latestContacts, state.Validated.RequestBody, strategy.contacts, strategy.mapper)
			if reconcileErr != nil {
				return corepipeline.Fail[persondto.Person](reconcileErr)
			}
			if !stillChanged {
				return corepipeline.Return(strategy.mapper.ToPersonResponse(latest, latestContacts), false)
			}
		}
		return corepipeline.Fail[persondto.Person](personhelpers.MapUpdateError(state.GID, err, strategy.mapper))
	}
	return corepipeline.Return(strategy.mapper.ToPersonResponse(state.UpdatedPerson, state.UpdatedContacts), false)
}
