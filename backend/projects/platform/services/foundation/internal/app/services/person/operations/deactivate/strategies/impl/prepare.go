package impl

import (
	"context"
	"time"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	deactivateflow "grovehub/services/foundation/internal/app/services/person/operations/deactivate/flows"
)

func (strategy *Deactivator) Prepare(ctx context.Context, state *deactivateflow.Deactivate) corepipeline.Outcome[persondto.Person] {
	if utils.IsEqual(state.Person.Status, entity.PersonStatusDeactivated) {
		return corepipeline.Return(strategy.mapper.ToPersonResponse(state.Person, state.Contacts), false)
	}
	updated := state.Person
	updated.Status = entity.PersonStatusDeactivated
	updated.Version = state.Person.Version + 1
	updated.UpdatedAt = time.Now().UTC()
	state.UpdatedPerson = updated
	return corepipeline.Next[persondto.Person]()
}
