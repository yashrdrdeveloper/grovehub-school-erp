// Package helpers contains helpers owned exclusively by the Person Create use case.
package helpers

import (
	"time"

	coreutils "grovehub/libs/core/utils"
	person "grovehub/services/foundation/internal/app/constants/domain"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
)

// NewPerson is use-case construction, not entity behavior.
func NewPerson(gid string, input persondto.CreatePerson, now time.Time) entity.Person {
	return entity.Person{
		GID:        gid,
		FirstName:  input.FirstName,
		MiddleName: coreutils.OptionalString(input.MiddleName),
		LastName:   input.LastName,
		Status:     entity.PersonStatusActive,
		Version:    person.InitialVersion,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}
