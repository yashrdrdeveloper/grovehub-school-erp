package impl

import (
	"context"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	personhelpers "grovehub/services/foundation/internal/app/services/person/helpers"
	updateflow "grovehub/services/foundation/internal/app/services/person/operations/update/flows"
	updatehelpers "grovehub/services/foundation/internal/app/services/person/operations/update/helpers"
)

func (strategy *Updater) Apply(ctx context.Context, state *updateflow.Update) corepipeline.Outcome[persondto.Person] {
	validated, err := coreannotation.Process(state.Request, strategy.validator.UpdateRules())
	if err != nil {
		return corepipeline.Fail[persondto.Person](err)
	}
	state.Validated = validated
	updated, contacts, changed, err := updatehelpers.ApplyPersonUpdate(ctx, state.Person, state.Contacts, validated.RequestBody, strategy.contacts, strategy.mapper)
	if err != nil {
		return corepipeline.Fail[persondto.Person](err)
	}
	if !changed {
		return corepipeline.Return(strategy.mapper.ToPersonResponse(state.Person, state.Contacts), false)
	}
	updated.Version = state.Person.Version + 1
	updated.UpdatedAt = time.Now().UTC()
	state.ContactsChanged = !updatehelpers.ContactsEqual(state.Contacts, contacts)
	if state.ContactsChanged {
		contacts = personhelpers.AssociateContacts(updated, contacts)
	}
	updated.SearchDetails = personhelpers.BuildPersonSearchDetails(updated, contacts)
	state.UpdatedPerson, state.UpdatedContacts = updated, contacts
	return corepipeline.Next[persondto.Person]()
}
