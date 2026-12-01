package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	personhelpers "grovehub/services/foundation/internal/app/services/person/helpers"
	deactivateflow "grovehub/services/foundation/internal/app/services/person/operations/deactivate/flows"
)

func (strategy *Deactivator) Load(ctx context.Context, state *deactivateflow.Deactivate) corepipeline.Outcome[persondto.Person] {
	state.GID = strategy.mapper.ToPersonGID(state.Request.Params)
	person, contacts, err := personhelpers.ReadPerson(ctx, state.GID, strategy.persons, strategy.contacts, strategy.mapper)
	if err != nil {
		return corepipeline.Fail[persondto.Person](err)
	}
	state.Person, state.Contacts = person, contacts
	return corepipeline.Next[persondto.Person]()
}
