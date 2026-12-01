package helpers

import (
	coreutils "grovehub/libs/core/utils"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
)

// applyNames updates only the supplied name fields and preserves PATCH tri-state.
func applyNames(person entity.Person, request persondto.UpdatePerson) (entity.Person, bool) {
	updatedPerson := person
	changed := false
	if request.FirstName.Set && coreutils.IsNotNull(request.FirstName.Value) && coreutils.IsNotEqual(*request.FirstName.Value, person.FirstName) {
		updatedPerson.FirstName = *request.FirstName.Value
		changed = true
	}
	if request.MiddleName.Set {
		if coreutils.IsNull(request.MiddleName.Value) {
			if coreutils.IsNotNull(person.MiddleName) {
				updatedPerson.MiddleName = nil
				changed = true
			}
		} else if coreutils.IsNotEqual(*request.MiddleName.Value, coreutils.NullableString(person.MiddleName)) {
			updatedPerson.MiddleName = coreutils.OptionalString(*request.MiddleName.Value)
			changed = true
		}
	}
	if request.LastName.Set && coreutils.IsNotNull(request.LastName.Value) && coreutils.IsNotEqual(*request.LastName.Value, person.LastName) {
		updatedPerson.LastName = *request.LastName.Value
		changed = true
	}
	return updatedPerson, changed
}
