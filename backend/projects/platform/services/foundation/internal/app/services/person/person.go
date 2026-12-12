package person

import (
	create "grovehub/services/foundation/internal/app/services/person/operations/create"
	deactivate "grovehub/services/foundation/internal/app/services/person/operations/deactivate"
	getbygid "grovehub/services/foundation/internal/app/services/person/operations/getbygid"
	resolve "grovehub/services/foundation/internal/app/services/person/operations/resolve"
	search "grovehub/services/foundation/internal/app/services/person/operations/search"
	update "grovehub/services/foundation/internal/app/services/person/operations/update"
)

// PersonService is internal to Foundation. Create and Update receive canonical
// DTOs from the owning controller's annotation and custom validation pipeline.
// External callers must use client/person, which traverses that same pipeline.
// Search owns query preparation through the injected validator before repository access.
type PersonService interface {
	create.CreateOperation
	resolve.ResolveOperation
	getbygid.GetByGIDOperation
	update.UpdateOperation
	search.SearchOperation
	deactivate.DeactivateOperation
}
