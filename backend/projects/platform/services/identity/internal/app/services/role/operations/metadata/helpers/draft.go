package helpers

import (
	"grovehub/services/identity/internal/app/constants/persona"
	repo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// Draft builds persistence metadata using the verified actor, never request scope.
func Draft(actor principal.Principal, name string, description string, personas []persona.Code) repo.Draft {
	return repo.Draft{
		TenantID:    actor.TenantID,
		ActorID:     actor.AccountID,
		Name:        name,
		Description: description,
		Personas:    personas,
	}
}
