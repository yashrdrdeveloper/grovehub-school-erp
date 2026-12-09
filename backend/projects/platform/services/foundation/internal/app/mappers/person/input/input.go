package input

import "grovehub/services/foundation/internal/app/entity"

// PersonResponse groups the person record and its independently loaded
// contacts for the generated response projection.
type PersonResponse struct {
	Person   entity.Person
	Contacts []entity.Contact
}
