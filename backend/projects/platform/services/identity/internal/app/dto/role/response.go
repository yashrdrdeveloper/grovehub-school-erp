package role

import (
	"time"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type Detail struct {
	RoleID      string         `json:"roleId"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	Personas    []authconstants.PersonaCode `json:"personas"`
	Version     int64          `json:"version"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}
