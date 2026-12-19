package authorization

import personconstants "grovehub/services/foundation/client/person/constants"

const (
	PersonCreate     = "foundation.persons.create"
	PersonGet        = personconstants.PersonGet
	PersonUpdate     = "foundation.persons.update"
	PersonSearch     = "foundation.persons.search"
	PersonResolve    = personconstants.PersonResolve
	PersonDeactivate = "foundation.persons.deactivate"
)
